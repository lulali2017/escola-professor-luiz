package main
import("archive/zip";"context";"fmt";"io";"os";"path/filepath";"strings";"regexp")

// StageSetupPackage extracts an already verified ZIP into a new private staging directory.
// Never overwrites an installed version or user data. Caller publishes after validation.
func StageSetupPackage(ctx context.Context,archive,root string,maxBytes int64)(string,error){
 if !filepath.IsAbs(root)||maxBytes<=0||maxBytes>128<<30{return "",fmt.Errorf("limites inválidos")}
 z,e:=zip.OpenReader(archive);if e!=nil{return "",e};defer z.Close()
 if len(z.File)==0||len(z.File)>50000{return "",fmt.Errorf("quantidade de entradas inválida")}
 segment:=regexp.MustCompile("^[A-Za-z0-9_-]+([.][A-Za-z0-9_-]+)*$")
 reserved:=regexp.MustCompile("^(CON|PRN|AUX|NUL|COM[0-9]|LPT[0-9])$")
 seen:=map[string]bool{}
 var declared uint64
 for _,f:=range z.File{
  if !f.Mode().IsRegular()||f.Flags&1!=0{return "",fmt.Errorf("entrada não regular ou criptografada")}
  for _,p:=range strings.Split(f.Name,"/"){
   if !segment.MatchString(p)||reserved.MatchString(strings.ToUpper(strings.Split(p,".")[0])){return "",fmt.Errorf("nome inválido")}
  }
  key:=strings.ToLower(f.Name);if seen[key]{return "",fmt.Errorf("entrada duplicada")};seen[key]=true
  if f.UncompressedSize64>uint64(maxBytes)-declared{return "",fmt.Errorf("limite excedido")};declared+=f.UncompressedSize64
 }
 for key:=range seen{p:=strings.Split(key,"/");for i:=1;i<len(p);i++{if seen[strings.Join(p[:i],"/")]{return "",fmt.Errorf("conflito arquivo/pasta")}}}
 stage,e:=os.MkdirTemp(root,"setup-stage-");if e!=nil{return "",e}
 success:=false;defer func(){if !success{os.RemoveAll(stage)}}()
 var total int64
 for _,f:=range z.File{
  if e=ctx.Err();e!=nil{return "",e}
  dest:=filepath.Join(stage,filepath.FromSlash(f.Name))
  if e=os.MkdirAll(filepath.Dir(dest),0700);e!=nil{return "",e}
  r,e:=f.Open();if e!=nil{return "",e}
  w,e:=os.OpenFile(dest,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{r.Close();return "",e}
  n,err:=io.Copy(w,io.LimitReader(r,int64(f.UncompressedSize64)+1))
  r.Close();ce:=w.Close()
  if err!=nil{return "",err};if ce!=nil{return "",ce}
  if n!=int64(f.UncompressedSize64)||n>maxBytes-total{return "",fmt.Errorf("tamanho inválido")};total+=n
 }
 success=true;return stage,nil
}
