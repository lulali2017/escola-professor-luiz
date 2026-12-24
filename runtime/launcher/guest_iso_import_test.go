package main
import (
 "context"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)
func TestImportGuestISO(t *testing.T){
 root:=t.TempDir()
 source:=filepath.Join(t.TempDir(),"original.iso")
 data:=[]byte("synthetic ISO fixture")
 if e:=os.WriteFile(source,data,0600);e!=nil{t.Fatal(e)}
 digest:=fmt.Sprintf("%x",sha256.Sum256(data))
 ctx:=context.Background()
 dest:=filepath.Join(root,"runtime","guest","media","debian.iso")
 if e:=ImportGuestISO(ctx,root,source,"debian",digest,int64(len(data)),false);e==nil{t.Fatal("consent bypass")}
 if e:=ImportGuestISO(ctx,root,source,"debian",fmt.Sprintf("%064x",0),int64(len(data)),true);e==nil{t.Fatal("digest bypass")}
 if _,e:=os.Stat(dest);!os.IsNotExist(e){t.Fatal("unexpected destination")}
 if e:=ImportGuestISO(ctx,root,source,"debian",digest,int64(len(data)),true);e!=nil{t.Fatal(e)}
 if e:=ImportGuestISO(ctx,root,source,"debian",digest,int64(len(data)),true);e==nil{t.Fatal("overwrite allowed")}
 for _,p:=range []string{source,dest}{b,e:=os.ReadFile(p);if e!=nil||string(b)!=string(data){t.Fatalf("file not preserved: %s",p)}}
}
