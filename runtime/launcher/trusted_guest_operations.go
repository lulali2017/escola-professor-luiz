package main
import (
 "bufio"
 "context"
 "fmt"
 "io"
)

// RunTrustedGuestOperation is a native-console entry point, not an HTTP handler.
// Installation requires an exclusively owned disposable guest disk and stable private root.
func RunTrustedGuestOperation(ctx context.Context,root,action,base,profile string,ram,cpus int,in *bufio.Reader,out io.Writer)error{
 if action!="create-disk"&&action!="install-guest"&&action!="start-guest"{return fmt.Errorf("operação inválida")}
 if base!="debian"&&base!="alpine"{return fmt.Errorf("base inválida")}
 if in==nil||out==nil{return fmt.Errorf("console obrigatório")}
 guestKey,qemuKey,e:=productionComponentKeys();if e!=nil{return e}
 manifest,sig,e:=ReadComponentMetadata(root,"qemu");if e!=nil{return e}
 if action=="create-disk"{return CreateAuthenticatedGuestDisk(ctx,root,base,manifest,sig,qemuKey,in,out)}
 if action=="start-guest"{return StartAuthenticatedGuest(ctx,root,base,profile,ram,cpus,manifest,sig,qemuKey,in,out)}
 catalog,catalogSig,e:=ReadComponentMetadata(root,"guest");if e!=nil{return e}
 return InstallCatalogGuest(ctx,root,base,profile,ram,cpus,catalog,catalogSig,guestKey,manifest,sig,qemuKey,in,out)
}
