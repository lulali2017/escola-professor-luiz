package main

import (
 "context"
 "fmt"
 "os"
 "sync"
)

var vmSession sync.Mutex

// RunGuest runs one explicitly authorized guest until exit.
// Caller must verify the bundled binary and standalone image (no backing files)
// against trusted release metadata before calling. No HTTP exposure.
func RunGuest(ctx context.Context,binary,image,machine string,host SetupHost,profile string,ram,cpus int,confirmed bool) error {
 if !confirmed{return fmt.Errorf("inicialização não autorizada")}
 if !vmSession.TryLock(){return fmt.Errorf("sessão virtual já ativa")}
 defer vmSession.Unlock()
 p,e:=CustomizeSetup(host,profile,ram,cpus);if e!=nil{return e}
 accel,_,e:=ProbeQEMU(ctx,binary,machine,p.AcceleratorCandidates);if e!=nil{return e}
 cmd,e:=PrepareQEMU(ctx,binary,image,machine,accel,p);if e!=nil{return e}
 cmd.Stdout=os.Stdout
 cmd.Stderr=os.Stderr
 return cmd.Run()
}
