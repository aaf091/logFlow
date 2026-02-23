use serde::Deserialize;

#[derive(Debug, Deserialize, Clone)]
pub struct Config {
    pub server_addr: String,
    pub host: String,
    pub watch_paths: Vec<String>,
    pub batch_size: usize,
    pub flush_interval_ms: u64,
}

impl Default for Config {
    fn default() -> Self {
        Config {
            server_addr: "http://127.0.0.1:50051".to_string(),
            host: hostname(),
            watch_paths: vec!["/tmp/logflow-test.log".to_string()],
            batch_size: 100,
            flush_interval_ms: 1000,
        }
    }
}

fn hostname() -> String {
    std::env::var("HOSTNAME").unwrap_or_else(|_| "unknown".to_string())
}