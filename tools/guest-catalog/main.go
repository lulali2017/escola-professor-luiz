package main
import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "strings"
)
type media struct{Base string;SHA256 string;Size int64}
func run(args []string)error{
 if len(args)!=4&&len(args)!=7{return fmt.Errorf("uso: guest-catalog destino.json base imagem.iso sha256-oficial [base imagem.iso sha256-oficial]")}
 result:=[]media{};seen:=map[string]bool{}
 for i:=1;i<len(args);i+=3{
 base,path,digest:=args[i],args[i+1],strings.ToLower(args[i+2])
 if (base!="debian"&&base!="alpine")||seen[base]{return fmt.Errorf("base inválida ou duplicada")}
 decoded,e:=hex.DecodeString(digest);if e!=nil||len(decoded)!=32{return fmt.Errorf("SHA-256 inválido")}
 if !strings.EqualFold(filepath.Ext(path),".iso"){return fmt.Errorf("extensão inválida")}
 st,e:=os.Lstat(path);if e!=nil{return e};if !st.Mode().IsRegular()||st.Size()<1||st.Size()>32*1024*1024*1024{return fmt.Errorf("imagem inválida")}
 f,e:=os.Open(path);if e!=nil{return e}
 actual,e:=f.Stat();if e!=nil||!os.SameFile(st,actual){f.Close();return fmt.Errorf("origem alterada")}
 h:=sha256.New();n,e:=io.Copy(h,io.LimitReader(f,st.Size()+1));f.Close()
 if e!=nil{return e};if n!=st.Size()||fmt.Sprintf("%x",h.Sum(nil))!=digest{return fmt.Errorf("imagem não corresponde ao SHA-256 informado")}
 result=append(result,media{base,digest,n});seen[base]=true
 }
 data,e:=json.MarshalIndent(map[string]interface{}{"format":"renasce-guest-catalog-v1","media":result},"","  ");if e!=nil{return e}
 f,e:=os.OpenFile(args[0],os.O_WRONLY|os.O_CREATE|os.O_EXCL,0644);if e!=nil{return e}
 if _,e=f.Write(data);e!=nil{f.Close();os.Remove(args[0]);return e};if e=f.Close();e!=nil{os.Remove(args[0]);return e};return nil
}
func main(){if e:=run(os.Args[1:]);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
