package main

import (
 "encoding/binary"
 "os"
 "path/filepath"
 "testing"
)

func TestGuestDiskHeader(t *testing.T) {
 cases:=[]struct{name string; change func([]byte); valid bool}{
  {"standalone",func(h []byte){},true},
  {"wrong magic",func(h []byte){h[0]=0},false},
  {"version two",func(h []byte){binary.BigEndian.PutUint32(h[4:8],2)},false},
  {"external backing",func(h []byte){binary.BigEndian.PutUint64(h[8:16],104)},false},
  {"encrypted",func(h []byte){binary.BigEndian.PutUint32(h[32:36],1)},false},
  {"external data feature",func(h []byte){binary.BigEndian.PutUint64(h[72:80],4)},false},
  {"oversized",func(h []byte){binary.BigEndian.PutUint64(h[24:32],33<<30)},false},
  {"zero capacity",func(h []byte){binary.BigEndian.PutUint64(h[24:32],0)},false},
 }
 for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
  root:=t.TempDir()
  dir:=filepath.Join(root,"runtime","guest","disks")
  if e:=os.MkdirAll(dir,0700);e!=nil{t.Fatal(e)}
  h:=make([]byte,104)
  binary.BigEndian.PutUint32(h[:4],0x514649fb)
  binary.BigEndian.PutUint32(h[4:8],3)
  binary.BigEndian.PutUint64(h[24:32],8<<30)
  tc.change(h)
  if e:=os.WriteFile(filepath.Join(dir,"renasce-debian.qcow2"),h,0600);e!=nil{t.Fatal(e)}
  e:=CheckGuestDiskHeader(root,"debian")
  if (e==nil)!=tc.valid{t.Fatalf("valid=%v, error=%v",tc.valid,e)}
 })}
}
