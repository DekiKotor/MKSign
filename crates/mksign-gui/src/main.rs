#![cfg_attr(all(windows, not(debug_assertions)), windows_subsystem = "windows")]

use serde_json::Value;
use slint::{ComponentHandle, ModelRc, SharedString, Timer, TimerMode, VecModel};
use std::cell::{Cell, RefCell};
use std::rc::Rc;
use std::sync::Arc;
use std::sync::atomic::{AtomicBool, Ordering};
use std::time::Duration;

slint::slint! {
    import { Button, VerticalBox, HorizontalBox } from "std-widgets.slint";
    import "../ui/fonts/NotoSans-Regular.ttf";
    import "../ui/fonts/NotoSans-Bold.ttf";
    struct PortalRow { name: string, url: string }
    export component Desktop inherits Window {
        title: "MKSign";
        default-font-family: "Noto Sans";
        default-font-size: 14px;
        min-width: 600px; min-height: 500px;
        preferred-width: 720px; preferred-height: 540px;
        background: #f2f5f9;
        in property <string> subtitle;
        in property <string> portals;
        in property <[PortalRow]> institutions;
        in property <string> blocked;
        in property <string> reason;
        in property <string> credentials;
        in property <string> issuer;
        in property <string> probe-label;
        in property <string> test-label;
        in property <string> probe-result;
        in property <string> test-result;
        in-out property <bool> busy: false;
        callback language(bool);
        callback refresh();
        callback self-test();
        VerticalBox {
            padding: 22px;
            spacing: 8px;
            HorizontalBox {
                padding: 0;
                Text { text: "MKSign"; font-size: 28px; font-weight: 700; color: #142a47; }
                Rectangle { horizontal-stretch: 1; }
                Button { text: "МК"; clicked => { root.language(true); } }
                Button { text: "EN"; clicked => { root.language(false); } }
            }
            Text { text: root.subtitle; font-size: 15px; color: rgb(64, 83, 110); }
            Rectangle { height: 1px; background: #c8d2e1; }
            Text { text: root.portals; font-size: 17px; font-weight: 700; color: #142a47; }
            for institution in root.institutions: VerticalLayout {
                spacing: 4px;
                Text { text: institution.name; font-size: 16px; font-weight: 600; color: #142a47; }
                Text { text: institution.url; color: rgb(64, 83, 110); }
            }
            Text { text: root.blocked; color: #813e11; font-weight: 600; wrap: word-wrap; }
            Text { text: root.reason; color: rgb(64, 83, 110); wrap: word-wrap; }
            Rectangle { height: 1px; background: #c8d2e1; }
            Text { text: root.credentials; font-size: 17px; font-weight: 700; color: #142a47; }
            Text { text: root.issuer; color: rgb(64, 83, 110); wrap: word-wrap; }
            Text { text: root.probe-result; color: #142a47; wrap: word-wrap; }
            Text { text: root.test-result; color: #142a47; wrap: word-wrap; }
            Rectangle { vertical-stretch: 1; }
            HorizontalBox {
                padding: 0;
                Button { text: root.probe-label; clicked => { root.refresh(); } }
                Button { text: root.test-label; enabled: !root.busy; clicked => { root.self-test(); } }
                Rectangle { horizontal-stretch: 1; }
            }
        }
    }
}

struct Screen {
    mk: Cell<bool>,
    en: Value,
    macedonian: Value,
    profiles: Vec<mksign_core::Institution>,
    probe: RefCell<Option<mksign_platform::CardProbe>>,
    test_state: Cell<&'static str>,
}

impl Screen {
    fn text(&self, key: &str) -> SharedString {
        let catalog = if self.mk.get() {
            &self.macedonian
        } else {
            &self.en
        };
        catalog[key].as_str().expect("missing translation").into()
    }

    fn render(&self, view: &Desktop) {
        view.set_subtitle(self.text("subtitle"));
        view.set_portals(self.text("portals"));
        let institutions = self
            .profiles
            .iter()
            .map(|profile| PortalRow {
                name: if self.mk.get() {
                    profile.name_mk.as_str()
                } else {
                    profile.name_en.as_str()
                }
                .into(),
                url: profile.entry_url.as_str().into(),
            })
            .collect::<Vec<_>>();
        view.set_institutions(ModelRc::new(VecModel::from(institutions)));
        view.set_blocked(self.text("blocked"));
        view.set_reason(self.text("portal_reason"));
        view.set_credentials(self.text("credentials"));
        view.set_issuer(self.text("issuer"));
        view.set_probe_label(self.text("probe"));
        view.set_test_label(self.text("test"));
        view.set_probe_result(match &*self.probe.borrow() {
            None => self.text("probing"),
            Some(r) if r.status == "NO_READERS" => self.text("no_readers"),
            Some(r) if r.status == "AVAILABLE" => {
                let cards = r.readers.iter().filter(|r| r.card_present).count();
                self.text("readers")
                    .replace("{readers}", &r.readers.len().to_string())
                    .replace("{cards}", &cards.to_string())
                    .into()
            }
            Some(r) => format!("{} ({})", self.text("unavailable"), r.status).into(),
        });
        view.set_test_result(self.text(self.test_state.get()));
    }
}

fn refresh(pending: Arc<AtomicBool>, sender: std::sync::mpsc::Sender<mksign_platform::CardProbe>) {
    if pending.swap(true, Ordering::AcqRel) {
        return;
    }
    std::thread::spawn(move || {
        let result = mksign_platform::probe_readers();
        let _ = sender.send(result);
        pending.store(false, Ordering::Release);
    });
}

fn run_synthetic_broker() -> anyhow::Result<()> {
    let mut path = std::env::current_exe()?;
    path.set_file_name(format!("mksign-broker{}", std::env::consts::EXE_SUFFIX));
    let mut broker = std::process::Command::new(path);
    #[cfg(windows)]
    {
        use std::os::windows::process::CommandExt;
        broker.creation_flags(0x08000000); // CREATE_NO_WINDOW for the companion console binary.
    }
    let output = broker
        .arg("--synthetic-self-test")
        .stdin(std::process::Stdio::null())
        .output()?;
    anyhow::ensure!(output.status.success(), "synthetic broker failed");
    let receipt: Value = serde_json::from_slice(&output.stdout)?;
    anyhow::ensure!(
        receipt["status"] == "LOCAL_PASS"
            && receipt["scope"] == "SYNTHETIC_PKCS12"
            && receipt["modified_message_rejected"] == true,
        "invalid synthetic broker result"
    );
    Ok(())
}

fn main() -> anyhow::Result<()> {
    let app = Desktop::new()?;
    let state = Rc::new(Screen {
        mk: Cell::new(
            sys_locale::get_locale().is_some_and(|l| l.split(['-', '_']).next() == Some("mk")),
        ),
        en: serde_json::from_str(include_str!("../ui/en.json"))?,
        macedonian: serde_json::from_str(include_str!("../ui/mk.json"))?,
        profiles: mksign_core::institutions().map_err(anyhow::Error::msg)?,
        probe: RefCell::new(None),
        test_state: Cell::new("test_ready"),
    });
    state.render(&app);
    let language_state = state.clone();
    let language_view = app.as_weak();
    app.on_language(move |mk| {
        language_state.mk.set(mk);
        if let Some(app) = language_view.upgrade() {
            language_state.render(&app);
        }
    });

    let (probe_tx, probe_rx) = std::sync::mpsc::channel();
    let pending = Arc::new(AtomicBool::new(false));
    let run_probe = move || refresh(pending.clone(), probe_tx.clone());
    run_probe();
    app.on_refresh(run_probe.clone());
    let auto = Timer::default();
    auto.start(TimerMode::Repeated, Duration::from_secs(4), run_probe);

    let (test_tx, test_rx) = std::sync::mpsc::channel();
    let test_state = state.clone();
    let test_view = app.as_weak();
    app.on_self_test(move || {
        if let Some(app) = test_view.upgrade() {
            app.set_busy(true);
            test_state.test_state.set("test_running");
            test_state.render(&app);
            let sender = test_tx.clone();
            std::thread::spawn(move || {
                let _ = sender.send(run_synthetic_broker().is_ok());
            });
        }
    });
    let poll = Timer::default();
    let poll_view = app.as_weak();
    poll.start(TimerMode::Repeated, Duration::from_millis(150), move || {
        let Some(app) = poll_view.upgrade() else {
            return;
        };
        let mut changed = false;
        if let Ok(probe) = probe_rx.try_recv() {
            state.probe.replace(Some(probe));
            changed = true;
        }
        if let Ok(test) = test_rx.try_recv() {
            app.set_busy(false);
            state
                .test_state
                .set(if test { "test_pass" } else { "test_failed" });
            changed = true;
        }
        if changed {
            state.render(&app);
        }
    });
    app.run()?;
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn catalogs_are_complete() {
        let en: Value = serde_json::from_str(include_str!("../ui/en.json")).unwrap();
        let mk: Value = serde_json::from_str(include_str!("../ui/mk.json")).unwrap();
        let en = en.as_object().unwrap();
        let mk = mk.as_object().unwrap();
        assert!(en.keys().eq(mk.keys()));
        assert!(
            mk.values()
                .chain(en.values())
                .all(|v| v.as_str().is_some_and(|s| !s.is_empty()))
        );
        for key in ["{readers}", "{cards}"] {
            assert!(mk["readers"].as_str().unwrap().contains(key));
        }
    }
}
