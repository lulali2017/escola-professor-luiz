package main

import (
 "crypto/ed25519"
 "crypto/rand"
 "encoding/hex"
 "fmt"
 "os"
)

func writeNew(path string,data []byte,mode os.FileMode)error{
 f,e:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,mode);if e!=nil{return e}
 if _,e=f.Write(data);e!=nil{f.Close();os.Remove(path);return e}
 if e=f.Close();e!=nil{os.Remove(path);return e};return nil
}
func run(args []string)error{
 if len(args)==3&&args[0]=="keygen"{
  pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{return e}
  if e=writeNew(args[1],[]byte(hex.EncodeToString(priv.Seed())),0600);e!=nil{return e}
  return writeNew(args[2],[]byte(hex.EncodeToString(pub)),0644)
 }
 if len(args)==4&&args[0]=="sign"{
  seedHex,e:=os.ReadFile(args[1]);if e!=nil{return e}
  seed,e:=hex.DecodeString(string(seedHex));if e!=nil||len(seed)!=ed25519.SeedSize{return fmt.Errorf("chave inválida")}
  st,e:=os.Stat(args[2]);if e!=nil{return e};if !st.Mode().IsRegular()||st.Size()<1||st.Size()>4*1024*1024{return fmt.Errorf("catálogo inválido")}
  data,e:=os.ReadFile(args[2]);if e!=nil{return e};if len(data)<1||len(data)>4*1024*1024{return fmt.Errorf("tamanho inválido")}
  return writeNew(args[3],ed25519.Sign(ed25519.NewKeyFromSeed(seed),data),0644)
 }
 return fmt.Errorf("uso: keygen chave-privada chave-publica | sign chave-privada catalogo assinatura")
}
func main(){if e:=run(os.Args[1:]);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
