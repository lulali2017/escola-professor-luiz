package main

import (
 "bufio"
 "context"
 "crypto/ed25519"
 "fmt"
 "io"
)

// CreateAuthenticatedGuestDisk is an internal orchestration entry point.
// The caller must supply an independently pinned key, an exclusive native
// console and a stable private bundle directory. Never expose it via HTTP.
func CreateAuthenticatedGuestDisk(ctx context.Context,root,base string,manifest,signature []byte,key ed25519.PublicKey,in *bufio.Reader,out io.Writer) error {
 if base!="debian"&&base!="alpine"{return fmt.Errorf("base inválida")}
 if in==nil||out==nil{return fmt.Errorf("console indisponível")}
 expected,e:=ParseSignedQEMUManifest(manifest,signature,key);if e!=nil{return e}
 if e=VerifyQEMUBundle(ctx,root,expected);e!=nil{return e}
 if !ConfirmDiskCreation(in,out,base){return fmt.Errorf("criação não autorizada")}
 // Repeat integrity verification after the interactive wait.
 if e=VerifyQEMUBundle(ctx,root,expected);e!=nil{return e}
 if e=ctx.Err();e!=nil{return e}
 return CreateGuestDisk(ctx,root,base,true)
}
