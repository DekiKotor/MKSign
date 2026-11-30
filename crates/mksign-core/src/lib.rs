use serde::{Deserialize, Serialize};
use std::collections::BTreeSet;
use std::sync::LazyLock;
use url::{Host, Url};

pub type Check<T> = Result<T, String>;

static INSTITUTION_SCHEMA: LazyLock<jsonschema::Validator> = LazyLock::new(|| {
    validator(include_str!(
        "../../../profiles/schemas/institution-v1.schema.json"
    ))
});
static PROVIDER_SCHEMA: LazyLock<jsonschema::Validator> = LazyLock::new(|| {
    validator(include_str!(
        "../../../profiles/schemas/provider-v1.schema.json"
    ))
});

fn validator(schema: &str) -> jsonschema::Validator {
    let schema = serde_json::from_str(schema).expect("embedded schema must be JSON");
    jsonschema::validator_for(&schema).expect("embedded JSON Schema must be valid")
}

fn validate_schema(input: &str, schema: &jsonschema::Validator) -> Check<()> {
    let value = serde_json::from_str(input).map_err(|error| error.to_string())?;
    schema.validate(&value).map_err(|error| error.to_string())
}

#[derive(Clone, Copy, Debug, Deserialize, Eq, Ord, PartialEq, PartialOrd, Serialize)]
#[serde(rename_all = "kebab-case")]
pub enum Backend {
    OfficialModern,
    NativeAdapter,
    JavaWorker,
    WindowsNpapi,
    LinuxNpapi,
}

#[derive(Clone, Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct Institution {
    pub schema_version: u32,
    pub id: String,
    pub revision: u32,
    pub status: String,
    pub name_en: String,
    pub name_mk: String,
    pub entry_url: String,
    pub ui_origins: Vec<String>,
    pub dependency_origins: Vec<String>,
    pub platforms: Vec<String>,
    pub backend_candidates: Vec<Backend>,
    pub credential_candidates: Vec<String>,
    pub signature_format: (),
    pub applet_signer_fingerprints: [(); 0],
    pub evidence: Vec<String>,
    pub blocker: String,
}

#[derive(Debug, Deserialize, Serialize)]
#[serde(deny_unknown_fields)]
pub struct Provider {
    pub schema_version: u32,
    pub id: String,
    pub revision: u32,
    pub status: String,
    pub name: String,
    pub trust_anchors: [(); 0],
    pub certificate_policies: [(); 0],
    pub evidence: Vec<String>,
    pub blocker: String,
}

fn fields(
    version: u32,
    revision: u32,
    id: &str,
    status: &str,
    blocker: &str,
    evidence: &[String],
) -> Check<()> {
    let valid_id = id.len() <= 64
        && id.split('-').all(|word| {
            !word.is_empty()
                && word
                    .bytes()
                    .all(|c| c.is_ascii_lowercase() || c.is_ascii_digit())
        });
    if version != 1
        || revision == 0
        || !valid_id
        || status != "candidate"
        || blocker.trim().is_empty()
        || !unique(evidence)
        || evidence.iter().any(|s| s.trim().is_empty())
    {
        return Err("invalid candidate metadata".into());
    }
    Ok(())
}

fn https_origin(raw: &str) -> Check<String> {
    let url = Url::parse(raw).map_err(|_| "invalid URL")?;
    let Some(Host::Domain(host)) = url.host() else {
        return Err("DNS hostname required".into());
    };
    let labels_valid = host.split('.').all(|label| {
        !label.is_empty()
            && !label.starts_with('-')
            && !label.ends_with('-')
            && label
                .bytes()
                .all(|c| c.is_ascii_alphanumeric() || c == b'-')
    });
    let origin = url.origin().ascii_serialization();
    if url.scheme() != "https"
        || !url.username().is_empty()
        || url.password().is_some()
        || url.port().is_some()
        || url.fragment().is_some()
        || !host.contains('.')
        || !labels_valid
        || url.as_str() != raw
        || !(raw == origin
            || raw
                .strip_prefix(&origin)
                .is_some_and(|s| s.starts_with('/')))
    {
        return Err(
            "only canonical HTTPS URLs with default port and DNS hostname are allowed".into(),
        );
    }
    Ok(origin)
}

fn unique<T: Ord>(items: &[T]) -> bool {
    items.iter().collect::<BTreeSet<_>>().len() == items.len()
}

impl Institution {
    pub fn parse(input: &str) -> Check<Self> {
        let profile: Self = serde_json::from_str(input).map_err(|e| e.to_string())?;
        validate_schema(input, &INSTITUTION_SCHEMA)?;
        fields(
            profile.schema_version,
            profile.revision,
            &profile.id,
            &profile.status,
            &profile.blocker,
            &profile.evidence,
        )?;
        let entry_origin = https_origin(&profile.entry_url)?;
        if profile.name_en.trim().is_empty()
            || profile.name_mk.trim().is_empty()
            || !profile.ui_origins.contains(&entry_origin)
            || !unique(&profile.ui_origins)
            || !unique(&profile.dependency_origins)
            || profile.backend_candidates.is_empty()
            || !unique(&profile.backend_candidates)
            || profile.platforms.is_empty()
            || !unique(&profile.platforms)
            || profile
                .platforms
                .iter()
                .any(|p| !matches!(p.as_str(), "windows-x86_64" | "linux-x86_64"))
            || profile.credential_candidates.is_empty()
            || !unique(&profile.credential_candidates)
            || profile
                .credential_candidates
                .iter()
                .any(|p| !matches!(p.as_str(), "pkcs11" | "pkcs12"))
        {
            return Err("missing or invalid institution capabilities".into());
        }
        for raw in profile.ui_origins.iter().chain(&profile.dependency_origins) {
            if https_origin(&format!("{raw}/"))? != *raw {
                return Err("origin must contain only scheme and hostname".into());
            }
        }
        if profile
            .dependency_origins
            .iter()
            .any(|origin| profile.ui_origins.contains(origin))
        {
            return Err("dependency and navigation origins must be distinct".into());
        }
        Ok(profile)
    }

    pub fn ranked_candidates(&self, platform: &str) -> Vec<Backend> {
        if !self.platforms.iter().any(|p| p == platform) {
            return vec![];
        }
        let mut candidates = self.backend_candidates.clone();
        candidates.retain(|route| match route {
            Backend::WindowsNpapi => platform == "windows-x86_64",
            Backend::LinuxNpapi => platform == "linux-x86_64",
            _ => true,
        });
        candidates.sort_unstable();
        candidates
    }
}

impl Provider {
    pub fn parse(input: &str) -> Check<Self> {
        let profile: Self = serde_json::from_str(input).map_err(|e| e.to_string())?;
        validate_schema(input, &PROVIDER_SCHEMA)?;
        fields(
            profile.schema_version,
            profile.revision,
            &profile.id,
            &profile.status,
            &profile.blocker,
            &profile.evidence,
        )?;
        if profile.name.trim().is_empty() {
            return Err("provider name is required".into());
        }
        Ok(profile)
    }
}

const ETAX: &str = include_str!("../../../profiles/institutions/ujp-etax.json");
const ESERVICES: &str = include_str!("../../../profiles/institutions/ujp-eservices.json");

pub fn institutions() -> Check<Vec<Institution>> {
    [ETAX, ESERVICES]
        .into_iter()
        .map(Institution::parse)
        .collect()
}

pub fn providers() -> Check<Vec<Provider>> {
    [
        include_str!("../../../profiles/providers/kibstrust.json"),
        include_str!("../../../profiles/providers/telekom-mk.json"),
    ]
    .into_iter()
    .map(Provider::parse)
    .collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn ranks_platform_candidates() {
        let mut portal = Institution::parse(ETAX).unwrap();
        portal.backend_candidates.reverse();
        assert_eq!(
            portal.ranked_candidates("linux-x86_64"),
            [
                Backend::OfficialModern,
                Backend::NativeAdapter,
                Backend::JavaWorker,
                Backend::LinuxNpapi
            ]
        );
        assert!(portal.ranked_candidates("windows-x86").is_empty());
        assert_eq!(providers().unwrap().len(), 2);
    }

    #[test]
    fn rejects_missing_unsafe_or_overstated_profiles() {
        for changed in [
            ETAX.replace("https:", "http:"),
            ETAX.replace("https://etax-fl", "https://user@etax-fl"),
            ETAX.replace("gov.mk", "gov.mk:443"),
            ETAX.replace("gov.mk", "gov.mk?unexpected"),
            ETAX.replace("\"candidate\"", "\"released\""),
            ETAX.replace("\"status\"", "\"unexpected\""),
            ETAX.replace(
                "\"ui_origins\": [",
                "\"ui_origins\": [\"https://etax-fl.ujp.gov.mk\",",
            ),
            ETAX.replace(
                "\"signature_format\": null",
                "\"signature_format\": \"CMS\"",
            ),
        ] {
            assert!(Institution::parse(&changed).is_err(), "{changed}");
        }
    }
}
