fn main() -> anyhow::Result<()> {
    if std::env::args().skip(1).collect::<Vec<_>>() != ["--synthetic-self-test"] {
        eprintln!("Broker accepts only its built-in synthetic self-test. Portal IPC is blocked.");
        std::process::exit(18);
    }
    let result = mksign_broker::synthetic_self_test()?;
    println!("{}", serde_json::to_string(&result)?);
    Ok(())
}
