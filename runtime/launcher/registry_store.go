package main

import (
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "sync"
)

var registryMu sync.Mutex
const registryLimit = 2 << 20

func checkRegistry(items []RNAInfo) error {
 if len(items)>1000{return fmt.Errorf("catálogo excede limite")}
 seen:=map[string]bool{}
 for _,x:=range items {
  if !rnaID.MatchString(x.ID)||!rnaVersion.MatchString(x.Version)||!registryHash.MatchString(x.SHA256)||seen[x.ID]{return fmt.Errorf("catálogo inválido")}
  seen[x.ID]=true
 }
 return nil
}

// root must be a trusted private data directory, outside the web server root.
func LoadRegistry(root string)([]RNAInfo,error){
 registryMu.Lock();defer registryMu.Unlock()
 f,e:=os.Open(filepath.Join(root,"registry.json"))
 if os.IsNotExist(e){return []RNAInfo{},nil};if e!=nil{return nil,e};defer f.Close()
 b,e:=io.ReadAll(io.LimitReader(f,registryLimit+1));if e!=nil{return nil,e}
 if len(b)>registryLimit{return nil,fmt.Errorf("catálogo grande demais")}
 var items []RNAInfo
 if e=json.Unmarshal(b,&items);e!=nil{return nil,e}
 if items==nil{return nil,fmt.Errorf("catálogo vazio inválido")}
 if e=checkRegistry(items);e!=nil{return nil,e};return items,nil
}

// SaveRegistry writes a snapshot. Multi-process coordination and recovery
// are not yet implemented. Never call with an untrusted root.
func SaveRegistry(root string,items []RNAInfo)error{
 registryMu.Lock();defer registryMu.Unlock()
 if e:=checkRegistry(items);e!=nil{return e}
 if items==nil{items=[]RNAInfo{}}
 b,e:=json.MarshalIndent(items,"","  ");if e!=nil{return e}
 if len(b)>registryLimit{return fmt.Errorf("catálogo grande demais")}
 if e=os.MkdirAll(root,0700);e!=nil{return e}
 f,e:=os.CreateTemp(root,"registry-*.tmp");if e!=nil{return e}
 defer os.Remove(f.Name())
 if _,e=f.Write(b);e!=nil{f.Close();return e}
 if e=f.Sync();e!=nil{f.Close();return e}
 if e=f.Close();e!=nil{return e}
 return os.Rename(f.Name(),filepath.Join(root,"registry.json"))
}
