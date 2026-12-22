package main
import("testing";"os";"path/filepath")
func TestSetupRecovery(t *testing.T){
 root:=t.TempDir()
 for _,v:=range []string{"1.0.0","1.1.0"}{if e:=os.MkdirAll(filepath.Join(root,"versions",v),0700);e!=nil{t.Fatal(e)}}
 personal:=filepath.Join(root,"personal.txt")
 if e:=os.WriteFile(personal,[]byte("preservar"),0600);e!=nil{t.Fatal(e)}
 if _,e:=SwitchSetupVersion(root,"1.0.0",false);e==nil{t.Fatal("aceitou sem confirmação")}
 for _,v:=range []string{"1.0.0","1.1.0","1.0.0"}{s,e:=SwitchSetupVersion(root,v,true);if e!=nil||s.Active!=v{t.Fatalf("%+v %v",s,e)}}
 if _,e:=SwitchSetupVersion(root,"9.0.0",true);e==nil{t.Fatal("aceitou versão ausente")}
 b,e:=os.ReadFile(personal);if e!=nil||string(b)!="preservar"{t.Fatal("dados alterados")}
}
