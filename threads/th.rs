use std::{thread,time::Duration,fs};
fn g(f:&str,k:&str)->String{fs::read_to_string(f).unwrap().lines().find(|l|l.starts_with(k)).unwrap().to_string()}
fn main(){ let n:usize=std::env::args().nth(1).unwrap().parse().unwrap();
 println!("before {} {}",g("/proc/self/status","VmHWM"),g("/proc/meminfo","KernelStack"));
 let mut h=vec![]; for i in 0..n { match thread::Builder::new().spawn(||thread::sleep(Duration::from_secs(5))) {Ok(x)=>h.push(x),Err(e)=>{println!("stopped at {i}: {e}");break}} }
 println!("with {} threads: {} {} {}",h.len(),g("/proc/self/status","VmHWM"),g("/proc/meminfo","KernelStack"),g("/proc/meminfo","PageTables"));
 for x in h{x.join().unwrap();} }
