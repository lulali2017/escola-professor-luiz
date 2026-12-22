package main

import (
 "os"
 "path/filepath"
 "regexp"
 "errors"
 "sync"
)

var storageMu sync.Mutex
var validStorageID=regexp.MustCompile("^[a-zA-Z0-9_-]{1,80}$")
const maxStorageBytes=8*1024*1024

// Storage is deliberately not exposed through HTTP yet.
type PortableStorage struct { Root string }
func (s PortableStorage) path(app,key string)(string,error){
 if !validStorageID.MatchString(app)||!validStorageID.MatchString(key){return "",errors.New("Identificador inválido")}
 return filepath.Join(s.Root,app,key+".json"),nil
}
func (s PortableStorage) Read(app,key string)([]byte,error){
 storageMu.Lock();defer storageMu.Unlock()
 p,e:=s.path(app,key);if e!=nil{return nil,e}
 info,e:=os.Stat(p);if e!=nil{return nil,e};if info.Size()>maxStorageBytes{return nil,errors.New("Arquivo excede limite")}
 return os.ReadFile(p)
}
func (s PortableStorage) Write(app,key string,data []byte)error{
 storageMu.Lock();defer storageMu.Unlock()
 if len(data)>maxStorageBytes{return errors.New("Arquivo excede limite")}
 p,e:=s.path(app,key);if e!=nil{return e}
 if e=os.MkdirAll(filepath.Dir(p),0700);e!=nil{return e}
 f,e:=os.CreateTemp(filepath.Dir(p),".renasce-*");if e!=nil{return e}
 defer os.Remove(f.Name())
 if _,e=f.Write(data);e!=nil{f.Close();return e}
 if e=f.Sync();e!=nil{f.Close();return e}
 if e=f.Close();e!=nil{return e}
 return os.Rename(f.Name(),p)
}
