package main

import("context";"crypto/sha256";"time";"fmt";"runtime")

type BenchmarkResult struct {
 OS string `json:"os"`
 Arch string `json:"arch"`
 Workload string `json:"workload"`
 Bytes int64 `json:"bytes"`
 Seconds float64 `json:"seconds"`
 MiBPerSecond float64 `json:"mib_per_second"`
}

// RunBenchmark performs a bounded, single-threaded CPU hash workload.
// Run the same build and workload in host, guest and native environments.
func RunBenchmark(ctx context.Context)(BenchmarkResult,error){
 r:=BenchmarkResult{OS:runtime.GOOS,Arch:runtime.GOARCH,Workload:"sha256-chain-64MiB-v1"}
 block:=make([]byte,64*1024)
 for i:=range block{block[i]=byte(i)}
 start:=time.Now()
 for i:=0;i<1024;i++{
  if err:=ctx.Err();err!=nil{return r,err}
  if time.Since(start)>10*time.Second{return r,fmt.Errorf("limite de tempo excedido")}
  sum:=sha256.Sum256(block)
  copy(block,sum[:])
  r.Bytes+=int64(len(block))
 }
 r.Seconds=time.Since(start).Seconds()
 if r.Seconds<=0{return r,fmt.Errorf("tempo inválido")}
 r.MiBPerSecond=float64(r.Bytes)/(1024*1024)/r.Seconds
 return r,nil
}
