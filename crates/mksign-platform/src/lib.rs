use directories::BaseDirs;
use serde::Serialize;
use std::path::PathBuf;

mod pcsc;
pub use pcsc::{CardProbe, Reader, probe_readers};

pub fn platform_id() -> String {
    format!("{}-{}", std::env::consts::OS, std::env::consts::ARCH)
}

pub fn app_data() -> Option<PathBuf> {
    let base = BaseDirs::new()?;
    #[cfg(windows)]
    let path = base.data_local_dir().join("MKSign");
    #[cfg(not(windows))]
    let path = base.data_local_dir().join("mksign");
    path.is_absolute().then_some(path)
}

#[derive(Serialize)]
pub struct Doctor {
    pub platform: String,
    pub supported_target: bool,
    pub pcsc: CardProbe,
    pub legacy_launch: &'static str,
    pub approved_legacy_components: usize,
    pub production_isolation: &'static str,
}

pub fn doctor() -> Doctor {
    let platform = platform_id();
    Doctor {
        supported_target: matches!(platform.as_str(), "windows-x86_64" | "linux-x86_64"),
        platform,
        pcsc: probe_readers(),
        legacy_launch: "BLOCKED",
        approved_legacy_components: 0,
        production_isolation: "NOT_IMPLEMENTED",
    }
}
