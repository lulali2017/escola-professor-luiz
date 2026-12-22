package main
import ("os";"path/filepath";"strings";"errors";"io";"sync")
type PortableFiles struct { Root string }
var fileMu sync.Mutex
// Root must be a trusted, dedicated data directory. Reject symlinks in existing components.
func (s PortableFiles) resolve(rel string)(string,error){
 if rel==""||filepath.IsAbs(rel)||strings.ContainsAny(rel,":\\\x00"){return "",errors.New("Caminho relativo inválido")}
 root,e:=filepath.Abs(s.Root);if e!=nil{return "",e}
 root,e=filepath.EvalSymlinks(root);if e!=nil{return "",e}
 p:=root
 for _,part:=range strings.Split(rel,"/"){
 if part==""||part=="."||part==".."||strings.HasSuffix(part,".")||strings.HasSuffix(part," "){return "",errors.New("Componente inválido")}
 p=filepath.Join(p,part)
 info,e:=os.Lstat(p);if e==nil&&info.Mode()&os.ModeSymlink!=0{return "",errors.New("Link simbólico não permitido")};if e!=nil&&!os.IsNotExist(e){return "",e}
 }
 return p,nil
}
func(s PortableFiles) Mkdir(rel string)error{fileMu.Lock();defer fileMu.Unlock();p,e:=s.resolve(rel);if e!=nil{return e};return os.MkdirAll(p,0700)}
func(s PortableFiles) List(rel string)([]os.DirEntry,error){fileMu.Lock();defer fileMu.Unlock();p,e:=s.resolve(rel);if e!=nil{return nil,e};return os.ReadDir(p)}
func(s PortableFiles) Copy(src,dst string)error{
 fileMu.Lock();defer fileMu.Unlock()
 a,e:=s.resolve(src);if e!=nil{return e};b,e:=s.resolve(dst);if e!=nil{return e}
 info,e:=os.Stat(a);if e!=nil{return e};if !info.Mode().IsRegular(){return errors.New("Somente arquivos regulares")}
 in,e:=os.Open(a);if e!=nil{return e};defer in.Close()
 out,e:=os.OpenFile(b,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return e}
 _,e=io.Copy(out,in);if e==nil{e=out.Sync()};ce:=out.Close();if e==nil{e=ce};if e!=nil{os.Remove(b)};return e
}
func(s PortableFiles) Move(src,dst string)error{
 fileMu.Lock();defer fileMu.Unlock()
 a,e:=s.resolve(src);if e!=nil{return e};b,e:=s.resolve(dst);if e!=nil{return e}
 if _,e=os.Lstat(b);!os.IsNotExist(e){return errors.New("Destino existente ou inacessível")}
 return os.Rename(a,b)
}
