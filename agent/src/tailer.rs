use crate::parser::parse_line;
use crate::proto::LogEntry;
use std::io::{BufRead, BufReader, Seek, SeekFrom};
use std::fs::File;
use std::path::Path;
use tokio::sync::mpsc::Sender;
use tracing::{error, info};

pub async fn tail_file(path: String, host: String, tx: Sender<LogEntry>) {
    info!("Starting to tail: {}", path);

    let source = Path::new(&path)
        .file_name()
        .unwrap_or_default()
        .to_string_lossy()
        .to_string();

    let mut file = match File::open(&path) {
        Ok(f) => f,
        Err(e) => {
            error!("Could not open {}: {}", path, e);
            return;
        }
    };

    // Seek to end so we only read new lines
    file.seek(SeekFrom::End(0)).unwrap();

    loop {
        let mut reader = BufReader::new(&file);
        let mut line = String::new();

        loop {
            line.clear();
            match reader.read_line(&mut line) {
                Ok(0) => break, // No new data, wait
                Ok(_) => {
                    let trimmed = line.trim_end();
                    if !trimmed.is_empty() {
                        let entry = parse_line(trimmed, &source, &host);
                        if tx.send(entry).await.is_err() {
                            error!("Receiver dropped, stopping tailer");
                            return;
                        }
                    }
                }
                Err(e) => {
                    error!("Read error on {}: {}", path, e);
                    break;
                }
            }
        }

        tokio::time::sleep(tokio::time::Duration::from_millis(100)).await;
    }
}