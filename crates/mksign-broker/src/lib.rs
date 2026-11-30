use anyhow::{Context, Result, ensure};
use openssl::asn1::{Asn1Integer, Asn1Time};
use openssl::bn::{BigNum, MsbOption};
use openssl::hash::MessageDigest;
use openssl::pkcs12::Pkcs12;
use openssl::pkey::{PKey, Private};
use openssl::rsa::Rsa;
use openssl::sign::{Signer, Verifier};
use openssl::x509::{X509, X509NameBuilder, extension::KeyUsage};
use serde::Serialize;
use sha2::{Digest, Sha256};
use std::fs::File;
use std::io::Read;
use std::path::Path;
use std::time::{Duration, Instant};
use zeroize::Zeroizing;

const TEST_MESSAGE: &[u8] = b"MKSign synthetic signature self-test v1";
const MAX_PFX: u64 = 8 * 1024 * 1024;

#[derive(Serialize)]
pub struct CertificateCheck {
    pub fingerprint_sha256: String,
    pub expires: String,
    pub valid_now: bool,
    pub key_matches: bool,
    pub issuer_trust: &'static str,
    pub portal_signing: &'static str,
}

struct Credential {
    key: PKey<Private>,
    cert: X509,
}

impl Credential {
    fn parse(der: &[u8], password: &str) -> Result<Self> {
        ensure!(
            der.len() <= MAX_PFX as usize && !der.is_empty(),
            "invalid PKCS#12 size"
        );
        ensure!(!password.contains('\0'), "invalid password");
        let parsed = Pkcs12::from_der(der)
            .and_then(|pfx| pfx.parse2(password))
            .map_err(|_| {
                anyhow::anyhow!("PKCS#12 could not be opened with the supplied password")
            })?;
        let key = parsed.pkey.context("PKCS#12 has no private key")?;
        let cert = parsed.cert.context("PKCS#12 has no certificate")?;
        ensure!(
            cert.public_key()?.public_eq(&key),
            "certificate and private key do not match"
        );
        Ok(Self { key, cert })
    }

    fn inspect(&self) -> Result<CertificateCheck> {
        let now = Asn1Time::days_from_now(0)?;
        Ok(CertificateCheck {
            fingerprint_sha256: self
                .cert
                .digest(MessageDigest::sha256())?
                .iter()
                .map(|b| format!("{b:02x}"))
                .collect(),
            expires: self.cert.not_after().to_string(),
            valid_now: self.cert.not_before() <= now && self.cert.not_after() > now,
            key_matches: true,
            issuer_trust: "UNVERIFIED",
            portal_signing: "BLOCKED",
        })
    }
}

pub fn inspect_pfx(path: &Path, password: &str) -> Result<CertificateCheck> {
    let mut data = Zeroizing::new(Vec::new());
    ensure!(path.is_file(), "PKCS#12 input must be a regular file");
    File::open(path)?.take(MAX_PFX + 1).read_to_end(&mut data)?;
    Credential::parse(&data, password)?.inspect()
}

#[derive(Debug, Clone, PartialEq, Eq)]
struct Request {
    digest: [u8; 32],
    credential: String,
    session: [u8; 16],
    origin: &'static str,
    mechanism: &'static str,
}

struct Approval {
    request: Request,
    expires: Instant,
    used: bool,
}

impl Approval {
    fn consume(&mut self, request: &Request, now: Instant) -> Result<()> {
        ensure!(
            !self.used && now < self.expires && &self.request == request,
            "approval invalid or expired"
        );
        self.used = true;
        Ok(())
    }
}

#[derive(Serialize)]
pub struct SelfTest {
    pub status: &'static str,
    pub scope: &'static str,
    pub algorithm: &'static str,
    pub modified_message_rejected: bool,
}

fn synthetic_pfx(password: &str) -> Result<Vec<u8>> {
    let key = PKey::from_rsa(Rsa::generate(2048)?)?;
    let mut name = X509NameBuilder::new()?;
    name.append_entry_by_text("CN", "MKSign Synthetic Fixture")?;
    let name = name.build();
    let mut serial = BigNum::new()?;
    serial.rand(127, MsbOption::ONE, false)?;
    let serial = Asn1Integer::from_bn(&serial)?;
    let mut cert = X509::builder()?;
    cert.set_version(2)?;
    cert.set_serial_number(&serial)?;
    cert.set_subject_name(&name)?;
    cert.set_issuer_name(&name)?;
    cert.set_pubkey(&key)?;
    let start = Asn1Time::days_from_now(0)?;
    let end = Asn1Time::days_from_now(1)?;
    cert.set_not_before(&start)?;
    cert.set_not_after(&end)?;
    cert.append_extension(KeyUsage::new().critical().digital_signature().build()?)?;
    cert.sign(&key, MessageDigest::sha256())?;
    Ok(Pkcs12::builder()
        .name("MKSign synthetic")
        .pkey(&key)
        .cert(&cert.build())
        .build2(password)?
        .to_der()?)
}

pub fn synthetic_self_test() -> Result<SelfTest> {
    let mut session = [0; 16];
    openssl::rand::rand_bytes(&mut session)?;
    let password = Zeroizing::new(
        session
            .iter()
            .map(|b| format!("{b:02x}"))
            .collect::<String>(),
    );
    let der = Zeroizing::new(synthetic_pfx(&password)?);
    let credential = Credential::parse(&der, &password)?;
    let check = credential.inspect()?;
    ensure!(
        check.valid_now,
        "fixture certificate outside validity interval"
    );
    let request = Request {
        digest: Sha256::digest(TEST_MESSAGE).into(),
        credential: check.fingerprint_sha256,
        session,
        origin: "local-fixture",
        mechanism: "rsa-pkcs1-sha256",
    };
    // Only this program-generated, one-use fixture receives automatic test authorization.
    let mut approval = Approval {
        request: request.clone(),
        expires: Instant::now() + Duration::from_secs(5),
        used: false,
    };
    approval.consume(&request, Instant::now())?;
    let signature =
        Signer::new(MessageDigest::sha256(), &credential.key)?.sign_oneshot_to_vec(TEST_MESSAGE)?;
    let cert_key = credential.cert.public_key()?;
    let public = PKey::public_key_from_der(&cert_key.public_key_to_der()?)?;
    let valid = Verifier::new(MessageDigest::sha256(), &public)?
        .verify_oneshot(&signature, TEST_MESSAGE)?;
    let tampered =
        Verifier::new(MessageDigest::sha256(), &public)?.verify_oneshot(&signature, b"modified")?;
    ensure!(valid && !tampered, "independent public-key check failed");
    Ok(SelfTest {
        status: "LOCAL_PASS",
        scope: "SYNTHETIC_PKCS12",
        algorithm: "RSA-PKCS1-v1_5-SHA256",
        modified_message_rejected: true,
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn encrypted_pfx_round_trip() {
        let der = synthetic_pfx("synthetic").unwrap();
        assert!(Credential::parse(&der, "wrong").is_err());
        assert!(Credential::parse(b"malformed", "synthetic").is_err());
        assert!(
            Credential::parse(&der, "synthetic")
                .unwrap()
                .inspect()
                .unwrap()
                .valid_now
        );
        assert_eq!(synthetic_self_test().unwrap().status, "LOCAL_PASS");
    }

    #[test]
    fn approval_is_exact_expiring_and_single_use() {
        let request = Request {
            digest: [5; 32],
            credential: "test".into(),
            session: [1; 16],
            origin: "local-fixture",
            mechanism: "rsa-pkcs1-sha256",
        };
        let now = Instant::now();
        let mut approval = Approval {
            request: request.clone(),
            expires: now + Duration::from_secs(1),
            used: false,
        };
        for wrong in [
            Request {
                digest: [6; 32],
                ..request.clone()
            },
            Request {
                credential: "other".into(),
                ..request.clone()
            },
            Request {
                origin: "other",
                ..request.clone()
            },
            Request {
                mechanism: "other",
                ..request.clone()
            },
            Request {
                session: [2; 16],
                ..request.clone()
            },
        ] {
            assert!(approval.consume(&wrong, now).is_err());
        }
        assert!(approval.consume(&request, approval.expires).is_err());
        approval.consume(&request, now).unwrap();
        assert!(approval.consume(&request, now).is_err());
    }
}
