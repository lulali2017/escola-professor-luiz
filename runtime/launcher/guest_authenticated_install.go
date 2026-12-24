package main

import (
 "bufio"
 "context"
 "crypto/ed25519"
 "fmt"
 "io"
 "runtime"
 "strings"
)

// InstallAuthenticatedGuest is internal only. Caller must independently
// authenticate ISO metadata and the pinned key, own an empty disposable
// guest disk exclusively, and keep the private directory stable.
func InstallAuthenticatedGuest(ctx context.Context,root,base,profile string,ram,cpus int,digest string,size int64,manifest,signature []byte,key ed25519.PublicKey,in *bufio.Reader,out io.Writer) error {
 if runtime.GOARCH!="amd64"&&runtime.GOARCH!="386"{return fmt.Errorf("instalador x86 experimental")}
 if base!="debian"&&base!="alpine"{return fmt.Errorf("base inválida")}
 if in==nil||out==nil{return fmt.Errorf("console indisponível")}
 if !vmSession.TryLock(){return fmt.Errorf("sessão virtual já ativa")}
 defer vmSession.Unlock()
 expected,e:=ParseSignedQEMUManifest(manifest,signature,key);if e!=nil{return e}
 if e=VerifyQEMUBundle(ctx,root,expected);e!=nil{return e}
 if e=VerifyGuestISO(ctx,root,base,digest,size);e!=nil{return e}
 host,e:=DetectSetupHost(root);if e!=nil{return e}
 if _,e=CustomizeSetup(host,profile,ram,cpus);e!=nil{return e}
 phrase:=fmt.Sprintf("INSTALAR %s %d %d",strings.ToUpper(base),ram,cpus)
 if _,e=fmt.Fprintf(out,"A instalação pode apagar dados do disco virtual dedicado. RAM: %d MiB; CPUs: %d. Digite %s.\n",ram,cpus,phrase);e!=nil{return e}
 line,e:=in.ReadSlice('\n');if e!=nil||strings.TrimSuffix(strings.TrimSuffix(string(line),"\n"),"\r")!=phrase{return fmt.Errorf("instalação não autorizada")}
 if e=VerifyQEMUBundle(ctx,root,expected);e!=nil{return e}
 host,e=DetectSetupHost(root);if e!=nil{return e}
 p,e:=CustomizeSetup(host,profile,ram,cpus);if e!=nil{return e}
 binary,e:=LocatePortableQEMU(root);if e!=nil{return e}
 accel,_,e:=ProbeQEMU(ctx,binary,"pc",p.AcceleratorCandidates);if e!=nil{return e}
 cmd,e:=PrepareGuestInstallCommand(ctx,root,base,digest,size,accel,p);if e!=nil{return e}
 cmd.Stdout=out;cmd.Stderr=out
 return cmd.Run()
}
