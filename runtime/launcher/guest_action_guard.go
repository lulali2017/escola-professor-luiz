package main

import (
 "crypto/rand"
 "crypto/subtle"
 "encoding/hex"
 "fmt"
 "sync"
 "time"
)

// GuestActionGuard binds a short-lived, single-use authorization to one
// action and base. Issue must only be called after trusted native consent.
// This is not yet exposed through HTTP.
type GuestActionGuard struct {
 mu sync.Mutex
 token,action,base string
 expires time.Time
}

func (g *GuestActionGuard) Issue(action,base string,confirmed bool)(string,error){
 if !confirmed{return "",fmt.Errorf("autorização necessária")}
 if action!="create-disk"&&action!="start-guest"{return "",fmt.Errorf("ação inválida")}
 if base!="debian"&&base!="alpine"{return "",fmt.Errorf("base inválida")}
 var b [32]byte
 if _,e:=rand.Read(b[:]);e!=nil{return "",e}
 g.mu.Lock();defer g.mu.Unlock()
 g.token=hex.EncodeToString(b[:]);g.action=action;g.base=base;g.expires=time.Now().Add(60*time.Second)
 return g.token,nil
}

func (g *GuestActionGuard) Consume(token,action,base string)bool{
 g.mu.Lock();defer g.mu.Unlock()
 if g.token==""||!time.Now().Before(g.expires)||g.action!=action||g.base!=base||subtle.ConstantTimeCompare([]byte(token),[]byte(g.token))!=1{return false}
 g.token="";g.action="";g.base="";g.expires=time.Time{}
 return true
}
