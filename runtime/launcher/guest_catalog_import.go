package main

import (
 "context"
 "crypto/ed25519"
 "fmt"
)

// ImportCatalogGuestISO obtains expected integrity metadata from an authenticated
// catalog rather than user-entered hashes. Caller supplies an independently
// pinned key, explicit consent and a stable private destination.
func ImportCatalogGuestISO(ctx context.Context,root,source,base string,catalog,signature []byte,key ed25519.PublicKey,confirmed bool)error{
 if !confirmed{return fmt.Errorf("importação não autorizada")}
 if e:=ctx.Err();e!=nil{return e}
 media,e:=ParseGuestCatalog(catalog,signature,key);if e!=nil{return e}
 m,ok:=media[base];if !ok{return fmt.Errorf("imagem não consta no catálogo autenticado")}
 return ImportGuestISO(ctx,root,source,base,m.SHA256,m.Size,true)
}
