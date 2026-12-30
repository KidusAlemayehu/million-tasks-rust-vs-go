# 1 million idle tasks: Go vs Rust

Code for the Dash Explains video. Linux only (it reads peak memory from /proc). Use a machine with at least 16 GB of free memory for a full run, or start with 100000 tasks.

    cd go && go build -o go-tasks . && ./go-tasks 1000000 brief
    cd rust && cargo build --release && ./target/release/rust-tasks 1000000 brief

Modes:
- `idle`: each task only sleeps for 10 seconds
- `1k`, `4k`: each task holds that much data while it sleeps
- `brief`: each task uses 4 KB, finishes with it, then sleeps
- `pool`: same as `brief`, with the buffer from sync.Pool (Go only)

The last line, `VmHWM`, is the highest memory Linux recorded, in KiB. Add `v` at the end for the size of each task.
Our results are in results.txt.
