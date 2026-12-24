package main

import (
 "bufio"
 "context"
 "crypto/ed25519"
 "fmt"
 "io"
)

// InstallCatalogGuest uses authenticated ISO metadata and the authenticated
// QEMU installer. Caller must pin both keys independently, own the private
// directory and an empty disposable disk exclusively, and supply a trusted console.
func InstallCatalogGuest(ctx context.Context,root,base,profile string,ram,cpus int,catalog,catalogSignature []byte,catalogKey ed25519.PublicKey,manifest,manifestSignature []byte,qemuKey ed25519.PublicKey,in *bufio.Reader,out io.Writer)error{
 if e:=ctx.Err();e!=nil{return e}
 media,e:=ParseGuestCatalog(catalog,catalogSignature,catalogKey);if e!=nil{return e}
 m,ok:=media[base];if !ok{return fmt.Errorf("imagem não consta no catálogo autenticado")}
 return InstallAuthenticatedGuest(ctx,root,base,profile,ram,cpus,m.SHA256,m.Size,manifest,manifestSignature,qemuKey,in,out)
}
