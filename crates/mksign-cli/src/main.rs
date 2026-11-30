use anyhow::{Context, Result, bail, ensure};
use clap::{Parser, Subcommand};
use mksign_adapters::InstitutionAdapter;
use serde::Serialize;
use serde_json::json;
use std::fs::OpenOptions;
use std::io::{self, IsTerminal, Write};
use std::path::PathBuf;
use zeroize::Zeroizing;

#[derive(Parser)]
#[command(name = "mksign", version, about = "MKSign technical preview")]
struct Cli {
    #[command(subcommand)]
    command: Command,
}

#[derive(Subcommand)]
enum Command {
    Doctor {
        #[arg(long)]
        json: bool,
    },
    Tokens {
        #[command(subcommand)]
        command: TokenCommand,
    },
    Profiles {
        #[command(subcommand)]
        command: ProfileCommand,
    },
    Components {
        #[command(subcommand)]
        command: ComponentCommand,
    },
    SelfTest {
        #[arg(long, default_value = "synthetic-pkcs12")]
        provider: String,
        #[arg(long)]
        credential: Option<String>,
    },
    Portal {
        #[command(subcommand)]
        command: PortalCommand,
    },
    Diagnostics {
        #[command(subcommand)]
        command: DiagnosticCommand,
    },
    Repair,
    Reset {
        #[arg(long)]
        app_data_only: bool,
        #[arg(long)]
        yes: bool,
    },
    InspectPfx {
        file: PathBuf,
    },
}

#[derive(Subcommand)]
enum TokenCommand {
    List {
        #[arg(long)]
        json: bool,
    },
}
#[derive(Subcommand)]
enum ProfileCommand {
    List {
        #[arg(long)]
        json: bool,
    },
    Validate {
        #[arg(long)]
        institution: Option<PathBuf>,
        #[arg(long)]
        provider: Option<PathBuf>,
    },
}
#[derive(Subcommand)]
enum ComponentCommand {
    Verify {
        #[arg(long)]
        json: bool,
    },
    Import {
        #[arg(long)]
        manifest: PathBuf,
        #[arg(long)]
        signature: PathBuf,
        #[arg(long)]
        file: PathBuf,
        #[arg(long)]
        synthetic: bool,
    },
}
#[derive(Subcommand)]
enum PortalCommand {
    Check {
        #[arg(long)]
        id: String,
        #[arg(long)]
        json: bool,
    },
    Launch {
        #[arg(long)]
        id: String,
    },
}
#[derive(Subcommand)]
enum DiagnosticCommand {
    Export {
        #[arg(long)]
        output: PathBuf,
    },
}

fn emit(value: &impl Serialize, compact: bool) -> Result<()> {
    if compact {
        println!("{}", serde_json::to_string(value)?);
    } else {
        println!("{}", serde_json::to_string_pretty(value)?);
    }
    Ok(())
}

fn data() -> Result<PathBuf> {
    mksign_platform::app_data().context("app data location unavailable")
}

fn registry() -> Result<Vec<mksign_core::Institution>> {
    mksign_core::institutions().map_err(anyhow::Error::msg)
}

fn portal(id: &str) -> Result<mksign_core::Institution> {
    registry()?
        .into_iter()
        .find(|profile| profile.id == id)
        .context("unknown institution")
}

fn read_profile(path: PathBuf) -> Result<String> {
    Ok(String::from_utf8(mksign_runtime::bounded_file(
        &path,
        64 * 1024,
    )?)?)
}

fn profile_command(command: ProfileCommand) -> Result<()> {
    match command {
        ProfileCommand::List { json } => {
            let providers = mksign_core::providers().map_err(anyhow::Error::msg)?;
            emit(
                &json!({"institutions": registry()?, "providers": providers}),
                json,
            )
        }
        ProfileCommand::Validate {
            institution,
            provider,
        } => {
            let institutions = registry()?;
            let providers = mksign_core::providers().map_err(anyhow::Error::msg)?;
            if let Some(path) = institution {
                mksign_core::Institution::parse(&read_profile(path)?)
                    .map_err(anyhow::Error::msg)?;
            }
            if let Some(path) = provider {
                mksign_core::Provider::parse(&read_profile(path)?).map_err(anyhow::Error::msg)?;
            }
            emit(
                &json!({"status":"VALID_CANDIDATES", "embedded_institutions":institutions.len(), "embedded_providers":providers.len()}),
                true,
            )
        }
    }
}

fn component_command(command: ComponentCommand) -> Result<()> {
    match command {
        ComponentCommand::Verify { json } => {
            let current = mksign_runtime::active_fixture(&data()?)?;
            emit(
                &json!({"active_synthetic_fixture":current,"approved_runtime_components":0}),
                json,
            )
        }
        ComponentCommand::Import {
            manifest,
            signature,
            file,
            synthetic,
        } => {
            ensure!(
                synthetic,
                "pass --synthetic for the inert test component. Release components are blocked"
            );
            let raw = mksign_runtime::bounded_file(&manifest, 4096)?;
            let signature = mksign_runtime::bounded_file(&signature, 64)?;
            let archive = mksign_runtime::bounded_file(&file, 65_536)?;
            let manifest = mksign_runtime::import_fixture(&data()?, &raw, &signature, &archive)?;
            emit(
                &json!({"status":"SYNTHETIC_COMPONENT_ACTIVE", "manifest":manifest}),
                true,
            )
        }
    }
}

fn diagnostics(output: PathBuf) -> Result<()> {
    let report = mksign_platform::doctor();
    let redacted = json!({
        "platform": report.platform, "supported_target": report.supported_target,
        "pcsc_status": report.pcsc.status, "reader_count": report.pcsc.readers.len(),
        "legacy_launch": report.legacy_launch, "production_isolation": report.production_isolation,
        "approved_legacy_components": report.approved_legacy_components
    });
    let mut opts = OpenOptions::new();
    opts.create_new(true).write(true);
    #[cfg(unix)]
    {
        use std::os::unix::fs::OpenOptionsExt;
        opts.mode(0o600);
    }
    let mut file = opts.open(output)?;
    serde_json::to_writer_pretty(&mut file, &redacted)?;
    writeln!(file)?;
    Ok(())
}

fn execute(command: Command) -> (u8, Result<()>) {
    match command {
        Command::Doctor { json } => (11, emit(&mksign_platform::doctor(), json)),
        Command::Tokens {
            command: TokenCommand::List { json },
        } => {
            let check = mksign_platform::probe_readers();
            let unavailable = !matches!(check.status, "AVAILABLE" | "NO_READERS");
            (
                11,
                emit(&check, json).and_then(|()| {
                    ensure!(
                        !unavailable,
                        "PC/SC unavailable. Check the OS smart-card service and reader driver"
                    );
                    Ok(())
                }),
            )
        }
        Command::Profiles { command } => (12, profile_command(command)),
        Command::Components { command } => (12, component_command(command)),
        Command::SelfTest {
            provider,
            credential,
        } => {
            if provider == "synthetic-pkcs12" && credential.is_none() {
                (
                    16,
                    mksign_broker::synthetic_self_test().and_then(|test| emit(&test, true)),
                )
            } else {
                (
                    18,
                    Err(anyhow::anyhow!(
                        "Hardware and institutional self-tests require validated profiles"
                    )),
                )
            }
        }
        Command::Portal {
            command: PortalCommand::Check { id, json },
        } => (
            10,
            portal(&id).and_then(|p| emit(&p.probe(&mksign_platform::platform_id()), json)),
        ),
        Command::Portal {
            command: PortalCommand::Launch { id },
        } => (
            10,
            portal(&id).and_then(|p| p.open_session().map_err(anyhow::Error::msg)),
        ),
        Command::Diagnostics {
            command: DiagnosticCommand::Export { output },
        } => (11, diagnostics(output)),
        Command::Repair => (
            12,
            (|| {
                let manifest = mksign_runtime::active_fixture(&data()?)?;
                emit(
                    &json!({"active_synthetic_fixture":manifest, "approved_runtime_components":0}),
                    true,
                )
            })(),
        ),
        Command::Reset { app_data_only, yes } => {
            if !app_data_only {
                return (2, Err(anyhow::anyhow!("pass --app-data-only")));
            }
            if !yes {
                return (
                    15,
                    Err(anyhow::anyhow!(
                        "pass --yes to confirm removal of the app-owned synthetic fixture"
                    )),
                );
            }
            (
                12,
                data().and_then(|root| mksign_runtime::reset_fixture(&root)),
            )
        }
        Command::InspectPfx { file } => (
            14,
            (|| {
                if !io::stdin().is_terminal() {
                    bail!("interactive terminal required");
                }
                let password = Zeroizing::new(rpassword::prompt_password(
                    "PKCS#12 password for local inspection: ",
                )?);
                emit(&mksign_broker::inspect_pfx(&file, &password)?, false)
            })(),
        ),
    }
}

fn main() -> std::process::ExitCode {
    let (code, result) = execute(Cli::parse().command);
    match result {
        Ok(()) => std::process::ExitCode::SUCCESS,
        Err(err) => {
            eprintln!("{err:#}");
            std::process::ExitCode::from(code)
        }
    }
}
