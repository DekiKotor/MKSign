use anyhow::{Context, Result, ensure};
use base64::{Engine, engine::general_purpose::STANDARD};
use ed25519_dalek::{Signature, VerifyingKey};
use fs2::FileExt;
use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};
use std::fs::{self, File, OpenOptions};
use std::io::{Cursor, Read, Write};
use std::path::Path;
use std::time::{SystemTime, UNIX_EPOCH};
use tempfile::NamedTempFile;
use zip::ZipArchive;

const FIXTURE_KEY: &[u8; 32] = include_bytes!("../../../tests/fixtures/component.public");
const MAX_ARCHIVE: usize = 65_536;
const MAX_MANIFEST: usize = 4096;
const STATE_NAME: &str = "synthetic-component.json";
const LOCK_NAME: &str = "synthetic-component.lock";

#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct Manifest {
    schema_version: u32,
    pub id: String,
    pub revision: u32,
    scope: String,
    architecture: String,
    bytes: usize,
    sha256: String,
    expires_unix: u64,
}

#[derive(Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
struct Stored {
    manifest: String,
    signature: String,
    archive: String,
}

pub fn bounded_file(path: &Path, max: usize) -> Result<Vec<u8>> {
    ensure!(path.is_file(), "expected a regular file");
    let mut out = Vec::new();
    File::open(path)?
        .take((max + 1) as u64)
        .read_to_end(&mut out)?;
    ensure!(out.len() <= max, "file too large");
    Ok(out)
}

fn trusted_manifest(raw: &[u8], signature: &[u8]) -> Result<Manifest> {
    ensure!(raw.len() <= MAX_MANIFEST, "manifest too large");
    let key = VerifyingKey::from_bytes(FIXTURE_KEY)?;
    key.verify_strict(raw, &Signature::from_slice(signature)?)?;
    let manifest: Manifest = serde_json::from_slice(raw)?;
    ensure!(
        manifest.schema_version == 1
            && manifest.id == "synthetic-component"
            && manifest.revision > 0
            && manifest.scope == "synthetic-only"
            && manifest.architecture == "any"
            && manifest.bytes <= MAX_ARCHIVE,
        "manifest lies outside synthetic fixture policy"
    );
    Ok(manifest)
}

pub fn verify_fixture(raw: &[u8], signature: &[u8], archive: &[u8]) -> Result<Manifest> {
    let manifest = trusted_manifest(raw, signature)?;
    let now = SystemTime::now().duration_since(UNIX_EPOCH)?.as_secs();
    ensure!(now < manifest.expires_unix, "manifest expired");
    ensure!(archive.len() == manifest.bytes, "archive size mismatch");
    ensure!(
        hex::encode(Sha256::digest(archive)) == manifest.sha256,
        "archive hash mismatch"
    );
    validate_zip(archive)?;
    Ok(manifest)
}

fn validate_zip(data: &[u8]) -> Result<()> {
    let mut archive = ZipArchive::new(Cursor::new(data))?;
    ensure!(archive.len() == 1, "expected exactly one fixture entry");
    let item = archive.by_index(0)?;
    let kind = item.unix_mode().unwrap_or_default() & 0o170000;
    ensure!(
        item.name_raw() == b"about.txt"
            && item.is_file()
            && matches!(kind, 0 | 0o100000)
            && item.size() <= 4096,
        "unexpected fixture entry"
    );
    let mut text = String::new();
    let length = item.size() as usize;
    item.take(4097).read_to_string(&mut text)?;
    ensure!(
        text.len() == length && text.len() <= 4096,
        "fixture entry length mismatch"
    );
    Ok(())
}

fn check_regular_or_missing(path: &Path) -> Result<bool> {
    match fs::symlink_metadata(path) {
        Ok(meta) if meta.file_type().is_file() => Ok(true),
        Ok(_) => anyhow::bail!("unexpected object in component store"),
        Err(e) if e.kind() == std::io::ErrorKind::NotFound => Ok(false),
        Err(e) => Err(e.into()),
    }
}

fn check_root(root: &Path) -> Result<bool> {
    match fs::symlink_metadata(root) {
        Ok(meta) if meta.file_type().is_dir() => Ok(true),
        Ok(_) => anyhow::bail!("unexpected component root"),
        Err(e) if e.kind() == std::io::ErrorKind::NotFound => Ok(false),
        Err(e) => Err(e.into()),
    }
}

fn read_state(root: &Path) -> Result<Option<Stored>> {
    let path = root.join(STATE_NAME);
    if !check_root(root)? || !check_regular_or_missing(&path)? {
        return Ok(None);
    }
    Ok(Some(serde_json::from_slice(&bounded_file(
        &path, 100_000,
    )?)?))
}

fn lock(root: &Path) -> Result<File> {
    if !check_root(root)? {
        let mut builder = fs::DirBuilder::new();
        #[cfg(unix)]
        {
            use std::os::unix::fs::DirBuilderExt;
            builder.mode(0o700);
        }
        builder.recursive(true).create(root)?;
        check_root(root)?;
    }
    let path = root.join(LOCK_NAME);
    check_regular_or_missing(&path)?;
    let file = OpenOptions::new()
        .create(true)
        .truncate(false)
        .read(true)
        .write(true)
        .open(path)?;
    FileExt::lock_exclusive(&file)?;
    Ok(file)
}

fn decoded(state: &Stored) -> Result<(Vec<u8>, Vec<u8>, Vec<u8>)> {
    Ok((
        STANDARD.decode(&state.manifest)?,
        STANDARD.decode(&state.signature)?,
        STANDARD.decode(&state.archive)?,
    ))
}

pub fn active_fixture(root: &Path) -> Result<Option<Manifest>> {
    let Some(state) = read_state(root)? else {
        return Ok(None);
    };
    let (manifest, signature, archive) = decoded(&state)?;
    Ok(Some(verify_fixture(&manifest, &signature, &archive)?))
}

pub fn import_fixture(
    root: &Path,
    raw: &[u8],
    signature: &[u8],
    archive: &[u8],
) -> Result<Manifest> {
    let manifest = verify_fixture(raw, signature, archive)?;
    let _lock = lock(root)?;
    if let Some(current) = read_state(root)? {
        let (previous_manifest, previous_signature, _) = decoded(&current)?;
        let previous = trusted_manifest(&previous_manifest, &previous_signature)?;
        ensure!(
            manifest.revision >= previous.revision,
            "fixture rollback denied"
        );
        ensure!(
            manifest.revision != previous.revision || raw == previous_manifest,
            "fixture revision conflict"
        );
    }
    let state = Stored {
        manifest: STANDARD.encode(raw),
        signature: STANDARD.encode(signature),
        archive: STANDARD.encode(archive),
    };
    let mut tmp = NamedTempFile::new_in(root)?;
    serde_json::to_writer(&mut tmp, &state)?;
    tmp.flush()?;
    tmp.as_file().sync_all()?;
    tmp.persist(root.join(STATE_NAME))
        .context("fixture activation failed")?;
    #[cfg(unix)]
    File::open(root)?.sync_all()?;
    Ok(manifest)
}

pub fn reset_fixture(root: &Path) -> Result<()> {
    if !check_root(root)? {
        return Ok(());
    }
    let _lock = lock(root)?;
    let path = root.join(STATE_NAME);
    if check_regular_or_missing(&path)? {
        fs::remove_file(path)?;
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    const RAW: &[u8] = include_bytes!("../../../tests/fixtures/component.manifest.json");
    const SIGNATURE: &[u8] = include_bytes!("../../../tests/fixtures/component.manifest.sig");
    const ZIP: &[u8] = include_bytes!("../../../tests/fixtures/component.zip");

    #[test]
    fn checks_signature_size_and_bytes() {
        assert!(verify_fixture(RAW, SIGNATURE, ZIP).is_ok());
        assert!(verify_fixture(RAW, &[0; 64], ZIP).is_err());
        assert!(verify_fixture(RAW, SIGNATURE, &ZIP[..ZIP.len() - 1]).is_err());
        let mut bytes = ZIP.to_vec();
        bytes[9] ^= 1;
        assert!(verify_fixture(RAW, SIGNATURE, &bytes).is_err());
    }

    #[test]
    fn rejects_traversal_links_and_unexpected_executables() {
        for (name, symlink) in [
            ("../about.txt", false),
            ("about.txt", true),
            ("run.exe", false),
        ] {
            let mut zip = zip::ZipWriter::new(Cursor::new(Vec::new()));
            if symlink {
                zip.add_symlink(
                    name,
                    "/etc/passwd",
                    zip::write::SimpleFileOptions::default(),
                )
                .unwrap();
            } else {
                zip.start_file(name, zip::write::SimpleFileOptions::default())
                    .unwrap();
                zip.write_all(b"test").unwrap();
            }
            assert!(validate_zip(&zip.finish().unwrap().into_inner()).is_err());
        }
    }

    #[test]
    fn denies_authenticated_rollback() {
        const NEW: &[u8] = include_bytes!("../../../tests/fixtures/component-v2.manifest.json");
        const NEW_SIGNATURE: &[u8] =
            include_bytes!("../../../tests/fixtures/component-v2.manifest.sig");
        let root = tempfile::tempdir().unwrap();
        import_fixture(root.path(), RAW, SIGNATURE, ZIP).unwrap();
        import_fixture(root.path(), NEW, NEW_SIGNATURE, ZIP).unwrap();
        let error = import_fixture(root.path(), RAW, SIGNATURE, ZIP).unwrap_err();
        assert!(error.to_string().contains("rollback denied"));
        assert_eq!(active_fixture(root.path()).unwrap().unwrap().revision, 2);
    }

    #[test]
    fn import_is_idempotent_and_failed_import_preserves_active_fixture() {
        let root = tempfile::tempdir().unwrap();
        assert!(active_fixture(root.path()).unwrap().is_none());
        for _ in 0..2 {
            import_fixture(root.path(), RAW, SIGNATURE, ZIP).unwrap();
        }
        assert!(import_fixture(root.path(), RAW, SIGNATURE, b"bad").is_err());
        assert_eq!(active_fixture(root.path()).unwrap().unwrap().revision, 1);
        fs::write(root.path().join("unrelated"), "retain").unwrap();
        reset_fixture(root.path()).unwrap();
        assert!(active_fixture(root.path()).unwrap().is_none());
        assert!(root.path().join("unrelated").exists());
    }
}
