package main
import (
 "bufio"
 "bytes"
 "context"
 "io"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func TestTrustedGuestOperationsRejectInvalid(t *testing.T){
 root:=t.TempDir()
 for _,v:=range [][2]string{{"unknown","debian"},{"create-disk","other"},{"create-disk","debian"},{"install-guest","alpine"},{"start-guest","debian"}}{
 if e:=RunTrustedGuestOperation(context.Background(),root,v[0],v[1],"lite",512,1,bufio.NewReader(strings.NewReader("")),io.Discard);e==nil{t.Fatalf("accepted %v",v)}
 }
 entries,e:=os.ReadDir(root);if e!=nil||len(entries)!=0{t.Fatal("unexpected mutation",e)}
}
func TestReadComponentMetadata(t *testing.T){
 root:=t.TempDir();dir:=filepath.Join(root,"runtime","trust")
 if e:=os.MkdirAll(dir,0700);e!=nil{t.Fatal(e)}
 data:=[]byte("{}");sig:=bytes.Repeat([]byte{1},64)
 for name,b:=range map[string][]byte{"guest-catalog.json":data,"guest-catalog.sig":sig}{if e:=os.WriteFile(filepath.Join(dir,name),b,0600);e!=nil{t.Fatal(e)}}
 d,s,e:=ReadComponentMetadata(root,"guest");if e!=nil||!bytes.Equal(d,data)||!bytes.Equal(s,sig){t.Fatal("read failed",e)}
 if _,_,e:=ReadComponentMetadata(root,"other");e==nil{t.Fatal("accepted unknown type")}
 if e:=os.WriteFile(filepath.Join(dir,"guest-catalog.sig"),make([]byte,65),0600);e!=nil{t.Fatal(e)}
 if _,_,e:=ReadComponentMetadata(root,"guest");e==nil{t.Fatal("accepted oversized signature")}
 if e:=os.WriteFile(filepath.Join(dir,"guest-catalog.json"),make([]byte,65537),0600);e!=nil{t.Fatal(e)}
 if _,_,e:=ReadComponentMetadata(root,"guest");e==nil{t.Fatal("accepted oversized catalog")}
}
