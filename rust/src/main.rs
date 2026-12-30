use std::{hint::black_box, time::Duration};
use tokio::time::sleep;
const S: Duration = Duration::from_secs(10);
async fn buf<const N: usize>(i: usize) {
    let mut b = [0u8; N];
    for (j, x) in b.iter_mut().enumerate() {
        *x = (i + j) as u8;
    }
    black_box(&mut b);
    sleep(S).await;
    black_box(&b);
}
#[inline(never)]
fn work4k(i: usize) {
    let mut b = [0u8; 4096];
    for (j, x) in b.iter_mut().enumerate() {
        *x = (i + j) as u8;
    }
    black_box(&mut b);
}
async fn brief(i: usize) {
    work4k(i);
    sleep(S).await
}
#[tokio::main]
async fn main() {
    let a: Vec<String> = std::env::args().collect();
    let n: usize = a[1].parse().unwrap();
    if a.len() > 3 {
        println!(
            "future sizes: idle={} 1k={} 4k={} brief={}",
            std::mem::size_of_val(&async { sleep(S).await }),
            std::mem::size_of_val(&buf::<1024>(0)),
            std::mem::size_of_val(&buf::<4096>(0)),
            std::mem::size_of_val(&brief(0))
        );
    }
    let mut h = Vec::with_capacity(n);
    for i in 0..n {
        h.push(match a[2].as_str() {
            "idle" => tokio::spawn(async { sleep(S).await }),
            "1k" => tokio::spawn(buf::<1024>(i)),
            "brief" => tokio::spawn(brief(i)),
            _ => tokio::spawn(buf::<4096>(i)),
        });
    }
    for x in h {
        x.await.unwrap();
    }
    let s = std::fs::read_to_string("/proc/self/status").unwrap();
    println!("{}", s.lines().find(|l| l.starts_with("VmHWM")).unwrap());
}
