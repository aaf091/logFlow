use crate::proto::LogEntry;
use std::collections::HashMap;
use uuid::Uuid;

pub fn parse_line(line: &str, source: &str, host: &str) -> LogEntry {
    let timestamp = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .unwrap()
        .as_nanos() as i64;

    // Try parsing as JSON first
    if let Ok(json) = serde_json::from_str::<serde_json::Value>(line) {
        let level = json["level"]
            .as_str()
            .or(json["severity"].as_str())
            .unwrap_or("INFO")
            .to_uppercase();

        let message = json["message"]
            .as_str()
            .or(json["msg"].as_str())
            .unwrap_or(line)
            .to_string();

        let mut fields: HashMap<String, String> = HashMap::new();
        if let Some(obj) = json.as_object() {
            for (k, v) in obj {
                if k != "level" && k != "message" && k != "msg" && k != "severity" {
                    fields.insert(k.clone(), v.to_string());
                }
            }
        }

        return LogEntry {
            id: Uuid::new_v4().to_string(),
            timestamp,
            level,
            source: source.to_string(),
            host: host.to_string(),
            message,
            fields,
        };
    }

    // Plaintext fallback — detect level from common patterns
    let level = if line.contains("ERROR") || line.contains("error") {
        "ERROR"
    } else if line.contains("WARN") || line.contains("warn") {
        "WARN"
    } else if line.contains("DEBUG") || line.contains("debug") {
        "DEBUG"
    } else {
        "INFO"
    }
    .to_string();

    LogEntry {
        id: Uuid::new_v4().to_string(),
        timestamp,
        level,
        source: source.to_string(),
        host: host.to_string(),
        message: line.to_string(),
        fields: HashMap::new(),
    }
}