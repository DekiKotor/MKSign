use anyhow::{Context, Result, bail, ensure};
use cryptoki::context::{CInitializeArgs, Pkcs11};
use cryptoki::mechanism::{Mechanism, MechanismType};
use cryptoki::object::{Attribute, AttributeType};
use cryptoki::session::{Session, UserType};
use cryptoki::types::AuthPin;
use openssl::bn::{BigNum, BigNumContext};
use openssl::ec::{EcGroup, EcKey, EcPoint};
use openssl::ecdsa::EcdsaSig;
use openssl::hash::MessageDigest;
use openssl::nid::Nid;
use openssl::pkey::PKey;
use openssl::rsa::Rsa;
use openssl::sign::Verifier;
use sha2::{Digest, Sha256};
use std::fs;
use std::path::Path;
use std::process::Command;

const MESSAGE: &[u8] = b"MKSign SoftHSM2 fixture signature v1";
const LABEL: &str = "MKSign ephemeral test slot";
const MAX_MODULE: usize = 32 * 1024 * 1024;

fn ensure_native_binary(data: &[u8]) -> Result<()> {
    let machine = if cfg!(windows) {
        ensure!(data.starts_with(b"MZ"), "expected PE module");
        let offset = data.get(60..64).context("truncated PE")?;
        let pe = u32::from_le_bytes(offset.try_into()?) as usize;
        let header = data
            .get(pe..pe.saturating_add(6))
            .context("invalid PE header")?;
        ensure!(&header[..4] == b"PE\0\0", "invalid PE signature");
        let expected = if cfg!(target_arch = "x86") {
            0x014c
        } else {
            0x8664
        };
        u16::from_le_bytes(header[4..6].try_into()?) == expected
    } else {
        ensure!(
            data.starts_with(b"\x7fELF") && data.get(5) == Some(&1),
            "expected little-endian ELF module"
        );
        let expected = if cfg!(target_arch = "x86") {
            (1, 3)
        } else {
            (2, 62)
        };
        data.get(4) == Some(&expected.0)
            && data.get(18..20).map(|b| u16::from_le_bytes([b[0], b[1]])) == Some(expected.1)
    };
    ensure!(machine, "module and worker architecture differ");
    Ok(())
}

fn copy_verified(module: &Path, sha256: &str, staged: &Path) -> Result<()> {
    ensure!(
        module.is_absolute(),
        "provide the absolute path to a trusted SoftHSM2 module"
    );
    let bytes = mksign_runtime::bounded_file(module, MAX_MODULE)?;
    ensure!(
        hex::encode(Sha256::digest(&bytes)) == sha256,
        "module SHA-256 mismatch"
    );
    ensure_native_binary(&bytes)?;
    fs::write(staged, bytes)?;
    Ok(())
}

fn rsa_test(session: &Session) -> Result<()> {
    let (public, private) = session.generate_key_pair(
        &Mechanism::RsaPkcsKeyPairGen,
        &[
            Attribute::ModulusBits(2048.into()),
            Attribute::PublicExponent(vec![1, 0, 1]),
            Attribute::Verify(true),
        ],
        &[
            Attribute::Sign(true),
            Attribute::Sensitive(true),
            Attribute::Extractable(false),
        ],
    )?;
    let signature = session.sign(&Mechanism::Sha256RsaPkcs, private, MESSAGE)?;
    let attrs = session.get_attributes(
        public,
        &[AttributeType::Modulus, AttributeType::PublicExponent],
    )?;
    let mut modulus = None;
    let mut exponent = None;
    for attribute in attrs {
        match attribute {
            Attribute::Modulus(bytes) => modulus = Some(BigNum::from_slice(&bytes)?),
            Attribute::PublicExponent(bytes) => exponent = Some(BigNum::from_slice(&bytes)?),
            _ => {}
        }
    }
    let key = PKey::from_rsa(Rsa::from_public_components(
        modulus.context("missing modulus")?,
        exponent.context("missing exponent")?,
    )?)?;
    let mut verifier = Verifier::new(MessageDigest::sha256(), &key)?;
    ensure!(
        verifier.verify_oneshot(&signature, MESSAGE)?,
        "independent RSA verification failed"
    );
    let mut verifier = Verifier::new(MessageDigest::sha256(), &key)?;
    ensure!(
        !verifier.verify_oneshot(&signature, b"modified")?,
        "modified message accepted"
    );
    Ok(())
}

fn ec_test(session: &Session) -> Result<()> {
    let p256_oid = hex::decode("06082a8648ce3d030107")?;
    let (public, private) = session.generate_key_pair(
        &Mechanism::EccKeyPairGen,
        &[Attribute::EcParams(p256_oid), Attribute::Verify(true)],
        &[
            Attribute::Sign(true),
            Attribute::Sensitive(true),
            Attribute::Extractable(false),
        ],
    )?;
    let digest = Sha256::digest(MESSAGE);
    let signature = session.sign(&Mechanism::Ecdsa, private, &digest)?;
    ensure!(signature.len() == 64, "unexpected P-256 signature length");
    let signature = EcdsaSig::from_private_components(
        BigNum::from_slice(&signature[..32])?,
        BigNum::from_slice(&signature[32..])?,
    )?;
    let attrs = session.get_attributes(public, &[AttributeType::EcPoint])?;
    let Some(Attribute::EcPoint(point)) = attrs.first() else {
        bail!("missing EC point");
    };
    ensure!(
        point.len() == 67 && point.starts_with(&[4, 65, 4]),
        "unexpected DER EC point"
    );
    let group = EcGroup::from_curve_name(Nid::X9_62_PRIME256V1)?;
    let mut ctx = BigNumContext::new()?;
    let point = EcPoint::from_bytes(&group, &point[2..], &mut ctx)?;
    let key = EcKey::from_public_key(&group, &point)?;
    ensure!(
        signature.verify(&digest, &key)?,
        "independent EC verification failed"
    );
    ensure!(
        !signature.verify(&Sha256::digest(b"modified"), &key)?,
        "modified EC message accepted"
    );
    Ok(())
}

fn pin() -> Result<AuthPin> {
    let mut bytes = [0u8; 12];
    openssl::rand::rand_bytes(&mut bytes)?;
    Ok(AuthPin::new(hex::encode(bytes)))
}

fn isolated_fixture(module: &Path) -> Result<()> {
    // The laboratory entry point is restricted to SoftHSM and creates its own fresh slot.
    let pkcs11 = Pkcs11::new(module)?;
    pkcs11.initialize(CInitializeArgs::OsThreads)?;
    let info = pkcs11.get_library_info()?;
    ensure!(
        info.manufacturer_id() == "SoftHSM",
        "only the SoftHSM test library is supported"
    );
    let slots = pkcs11.get_all_slots()?;
    let [slot] = slots.as_slice() else {
        bail!("expected a fresh, empty SoftHSM store");
    };
    ensure!(
        !pkcs11.get_token_info(*slot)?.token_initialized(),
        "refusing to modify an initialized token"
    );
    let so_pin = pin()?;
    let user_pin = pin()?;
    pkcs11.init_token(*slot, &so_pin, LABEL)?;
    let slots = pkcs11.get_slots_with_initialized_token()?;
    let [slot] = slots.as_slice() else {
        bail!("expected one initialized fixture slot");
    };
    ensure!(
        pkcs11.get_token_info(*slot)?.label() == LABEL,
        "unexpected fixture token"
    );
    let session = pkcs11.open_rw_session(*slot)?;
    session.login(UserType::So, Some(&so_pin))?;
    session.init_pin(&user_pin)?;
    session.logout()?;
    session.login(UserType::User, Some(&user_pin))?;
    let mechanisms = pkcs11.get_mechanism_list(*slot)?;
    rsa_test(&session)?;
    let ec = if mechanisms.contains(&MechanismType::ECC_KEY_PAIR_GEN)
        && mechanisms.contains(&MechanismType::ECDSA)
    {
        ec_test(&session)?;
        "LOCAL_PASS"
    } else {
        "UNSUPPORTED_BY_FIXTURE_MODULE"
    };
    session.logout()?;
    println!(
        "{}",
        serde_json::json!({"scope":"SYNTHETIC_SOFTHSM2","rsa":"LOCAL_PASS","p256":ec})
    );
    Ok(())
}

fn execute() -> Result<()> {
    let args: Vec<_> = std::env::args_os().skip(1).collect();
    let [action, module, digest] = args.as_slice() else {
        bail!(
            "usage: mksign-pkcs11-worker --softhsm-fixture-verified <absolute-module-path> <sha256>"
        );
    };
    let digest = digest.to_str().context("invalid digest")?;
    if action == "--internal-softhsm-fixture" {
        // Recheck the private copy before handing it to the loader.
        let data = mksign_runtime::bounded_file(Path::new(module), MAX_MODULE)?;
        ensure!(
            hex::encode(Sha256::digest(&data)) == digest,
            "fixture module changed"
        );
        ensure_native_binary(&data)?;
        return isolated_fixture(Path::new(module));
    }
    ensure!(
        action == "--softhsm-fixture-verified",
        "hardware worker operation is not implemented"
    );
    let temp = tempfile::tempdir()?;
    let library = temp.path().join(if cfg!(windows) {
        "softhsm2.dll"
    } else {
        "libsofthsm2.so"
    });
    copy_verified(Path::new(module), digest, &library)?;
    let store = temp.path().join("tokens");
    fs::create_dir(&store)?;
    let config = temp.path().join("softhsm2.conf");
    let store = store.to_str().context("invalid temporary path")?;
    ensure!(!store.contains(['\r', '\n']), "invalid temporary path");
    fs::write(
        &config,
        format!("directories.tokendir = {store}\nobjectstore.backend = file\nlog.level = ERROR\n"),
    )?;
    let status = Command::new(std::env::current_exe()?)
        .args([
            std::ffi::OsStr::new("--internal-softhsm-fixture"),
            library.as_os_str(),
            args[2].as_os_str(),
        ])
        .env("SOFTHSM2_CONF", &config)
        .current_dir(temp.path())
        .stdin(std::process::Stdio::null())
        .status()?;
    ensure!(status.success(), "SoftHSM2 fixture worker failed");
    Ok(())
}

fn main() -> std::process::ExitCode {
    match execute() {
        Ok(()) => std::process::ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("{error:#}");
            std::process::ExitCode::from(16)
        }
    }
}
