FROM rust:1.85-slim AS builder
WORKDIR /app
RUN apt-get update && apt-get install -y protobuf-compiler
COPY . .
COPY ../proto ../proto
RUN cargo build --release

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=builder /app/target/release/agent .
CMD ["./agent"]