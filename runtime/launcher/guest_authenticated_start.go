package main

import (
 "bufio"
 "context"
 "crypto/ed25519"
 "fmt"
 "io"
 "strings"
)

// StartAuthenticatedGuest requires an independently pinned key, exclusive
// native console, stable private bundle and an exclusively owned guest disk.
// This is not an HTTP handler.
func StartAuthenticatedGuest(ctx context.Context,root,base,profile string,ram,cpus int,manifest,signature []byte,key ed25519.PublicKey,in *bufio.Reader,out io.Writer) error {
 if base!="debian"&&base!="alpine"{return fmt.Errorf("base inválida")}
 if in==nil||out==nil{return fmt.Errorf("console indisponível")}
 if ram<512||ram%128!=0||cpus<1{return fmt.Errorf("recursos inválidos")}
 expected,e:=ParseSignedQEMUManifest(manifest,signature,key);if e!=nil{return e}
 if e=VerifyQEMUBundle(ctx,root,expected);e!=nil{return e}
 phrase:=fmt.Sprintf("INICIAR %s %d %d",strings.ToUpper(base),ram,cpus)
 if _,e=fmt.Fprintf(out,"Máquina: %s; RAM: %d MiB; CPUs: %d; perfil: %q. Digite %s para confirmar.\n",base,ram,cpus,profile,phrase);e!=nil{return e}
 line,e:=in.ReadSlice('\n');if e!=nil||strings.TrimSuffix(strings.TrimSuffix(string(line),"\n"),"\r")!=phrase{return fmt.Errorf("inicialização não autorizada")}
 if e=VerifyQEMUBundle(ctx,root,expected);e!=nil{return e}
 if e=ctx.Err();e!=nil{return e}
 return StartPreparedGuest(ctx,root,base,profile,ram,cpus,true,true)
}
