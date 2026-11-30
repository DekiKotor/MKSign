use mksign_core::{Backend, Institution};
use serde::Serialize;

#[derive(Serialize)]
pub struct PortalCheck<'a> {
    pub id: &'a str,
    pub entry_url: &'a str,
    pub acceptance: &'static str,
    pub launch: &'static str,
    pub blocker: &'a str,
    pub candidates: Vec<Backend>,
}

pub trait InstitutionAdapter {
    fn probe(&self, platform: &str) -> PortalCheck<'_>;
    fn open_session(&self) -> Result<(), &'static str>;
}

impl InstitutionAdapter for Institution {
    fn probe(&self, platform: &str) -> PortalCheck<'_> {
        PortalCheck {
            id: &self.id,
            entry_url: &self.entry_url,
            acceptance: "UNTESTED",
            launch: "BLOCKED",
            blocker: &self.blocker,
            candidates: self.ranked_candidates(platform),
        }
    }

    fn open_session(&self) -> Result<(), &'static str> {
        Err("No evidence-backed UJP adapter or verified isolation is available")
    }
}
