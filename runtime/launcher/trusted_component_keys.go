package main

import (
 "crypto/ed25519"
 "encoding/hex"
 "fmt"
)

// Public keys are intentionally empty until independently verified release
// signing keys are provisioned in reviewed source. Never embed private keys.
const productionGuestCatalogKeyHex = ""
const productionQEMUManifestKeyHex = ""

func productionComponentKeys()(ed25519.PublicKey,ed25519.PublicKey,error){
 guest,e:=hex.DecodeString(productionGuestCatalogKeyHex)
 if e!=nil||len(guest)!=ed25519.PublicKeySize{return nil,nil,fmt.Errorf("chave de catálogo de produção indisponível")}
 qemu,e:=hex.DecodeString(productionQEMUManifestKeyHex)
 if e!=nil||len(qemu)!=ed25519.PublicKeySize{return nil,nil,fmt.Errorf("chave QEMU de produção indisponível")}
 return ed25519.PublicKey(guest),ed25519.PublicKey(qemu),nil
}
