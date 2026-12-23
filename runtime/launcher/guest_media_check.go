package main

import (
 "context"
 "fmt"
 "path/filepath"
)

// VerifyGuestISO requires a digest and size from trusted release metadata.
// A successful check does not prove the ISO boots or verify QEMU itself.
func VerifyGuestISO(ctx context.Context,root,base,digest string,size int64) error {
 if !filepath.IsAbs(root){return fmt.Errorf("raiz absoluta necessária")}
 if base!="debian"&&base!="alpine"{return fmt.Errorf("base inválida")}
 actual,found,e:=guestFile(root,"runtime","guest","media",base+".iso")
 if e!=nil{return e}
 if !found{return fmt.Errorf("imagem ISO ausente")}
 if actual!=size{return fmt.Errorf("tamanho diferente dos metadados")}
 return VerifyBootMediaImage(ctx,filepath.Join(root,"runtime","guest","media",base+".iso"),digest,size)
}
