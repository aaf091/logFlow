mod config;
mod parser;
mod shipper;
mod tailer;

pub mod proto {
    tonic::include_proto!("logflow");
}

use config::Config;
use tokio::sync::mpsc;
use tracing::info;

#[tokio::main]
async fn main() {
    tracing_subscriber::fmt::init();

    let config = Config::default();
    info!("Starting logflow agent on host: {}", config.host);
    info!("Watching paths: {:?}", config.watch_paths);

    let (tx, rx) = mpsc::channel(1000);

    // Spawn a tailer for each watched path
    for path in &config.watch_paths {
        let tx_clone = tx.clone();
        let path_clone = path.clone();
        let host_clone = config.host.clone();
        tokio::spawn(async move {
            tailer::tail_file(path_clone, host_clone, tx_clone).await;
        });
    }

    // Run the shipper (blocks forever)
    shipper::run_shipper(rx, config).await;
}