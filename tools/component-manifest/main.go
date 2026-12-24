package main
import (
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "strings"
)
func run(args []string)error{
 if len(args)!=4{return fmt.Errorf("uso: component-manifest pasta-qemu sistema arquitetura manifesto.json")}
 root,system,arch,dest:=args[0],args[1],args[2],args[3]
 if system!="windows"&&system!="linux"&&system!="darwin"{return fmt.Errorf("sistema inválido")}
 if arch!="amd64"&&arch!="386"&&arch!="arm64"{return fmt.Errorf("arquitetura inválida")}
 st,e:=os.Lstat(root);if e!=nil{return e};if !st.IsDir()||st.Mode()&os.ModeSymlink!=0{return fmt.Errorf("pasta inválida")}
 files:=map[string]string{};seen:=map[string]bool{}
 e=filepath.WalkDir(root,func(p string,d os.DirEntry,err error)error{
 if err!=nil{return err};if d.IsDir(){return nil}
 st,e:=d.Info();if e!=nil{return e};if !st.Mode().IsRegular(){return fmt.Errorf("arquivo não regular: %s",p)}
 rel,e:=filepath.Rel(root,p);if e!=nil{return e};rel=filepath.ToSlash(rel)
 if len(rel)>1024||strings.ContainsAny(rel,"\\:\x00")||seen[strings.ToLower(rel)]||len(files)>=20000{return fmt.Errorf("caminho inválido")}
 for _,part:=range strings.Split(rel,"/"){if part==""||part=="."||part==".."||strings.HasSuffix(part,".")||strings.HasSuffix(part," "){return fmt.Errorf("nome inválido")}}
 f,e:=os.Open(p);if e!=nil{return e};defer f.Close()
 actual,e:=f.Stat();if e!=nil{return e};if !os.SameFile(st,actual){return fmt.Errorf("arquivo alterado")}
 h:=sha256.New();if _,e=io.Copy(h,f);e!=nil{return e}
 files[rel]=fmt.Sprintf("%x",h.Sum(nil));seen[strings.ToLower(rel)]=true;return nil
 });if e!=nil{return e}
 if len(files)==0{return fmt.Errorf("pacote vazio")}
 data,e:=json.MarshalIndent(map[string]interface{}{"format":"renasce-qemu-manifest-v1","os":system,"arch":arch,"files":files},"","  ");if e!=nil{return e}
 if len(data)>4*1024*1024{return fmt.Errorf("manifesto excede limite")}
 f,e:=os.OpenFile(dest,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0644);if e!=nil{return e}
 if _,e=f.Write(data);e!=nil{f.Close();os.Remove(dest);return e};if e=f.Close();e!=nil{os.Remove(dest);return e};return nil
}
func main(){if e:=run(os.Args[1:]);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
