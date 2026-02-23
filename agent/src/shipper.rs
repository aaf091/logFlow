use crate::config::Config;
use crate::proto::{log_ingest_client::LogIngestClient, LogBatch, LogEntry};
use tokio::sync::mpsc::Receiver;
use tokio::time::{interval, Duration};
use tracing::{error, info};

pub async fn run_shipper(mut rx: Receiver<LogEntry>, config: Config) {
    let mut client = loop {
        match LogIngestClient::connect(config.server_addr.clone()).await {
            Ok(c) => {
                info!("Connected to server at {}", config.server_addr);
                break c;
            }
            Err(e) => {
                error!("Could not connect to server: {}. Retrying in 2s...", e);
                tokio::time::sleep(Duration::from_secs(2)).await;
            }
        }
    };

    let mut batch: Vec<LogEntry> = Vec::new();
    let mut flush_timer = interval(Duration::from_millis(config.flush_interval_ms));

    loop {
        tokio::select! {
            Some(entry) = rx.recv() => {
                batch.push(entry);
                if batch.len() >= config.batch_size {
                    flush(&mut client, &mut batch).await;
                }
            }
            _ = flush_timer.tick() => {
                if !batch.is_empty() {
                    flush(&mut client, &mut batch).await;
                }
            }
        }
    }
}

async fn flush(
    client: &mut LogIngestClient<tonic::transport::Channel>,
    batch: &mut Vec<LogEntry>,
) {
    let entries = std::mem::take(batch);
    let count = entries.len();
    let request = tonic::Request::new(LogBatch { entries });

    match client.send_logs(request).await {
        Ok(resp) => {
            let ack = resp.into_inner();
            info!("Shipped {} logs, server accepted {}", count, ack.accepted);
        }
        Err(e) => {
            error!("Failed to ship logs: {}", e);
        }
    }
}