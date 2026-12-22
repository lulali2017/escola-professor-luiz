package main
import("os";"path/filepath";"fmt";"sort")

type CleanupCandidate struct{
 ID string `json:"id"`
 SHA256 string `json:"sha256"`
 Bytes int64 `json:"bytes"`
}
// ScanUnusedPackages is read-only. All catalog snapshots must be readable.
// A candidate is not proof that deletion is safe (running apps may use it).
// Caller must serialize with maintenance and use a trusted private root.
func ScanUnusedPackages(root string)([]CleanupCandidate,error){
 active,e:=LoadRegistry(root);if e!=nil{return nil,e}
 if _,e=os.Stat(filepath.Join(root,"registry.json"));e!=nil{return nil,e}
 protected:=map[string]bool{}
 for _,a:=range active{protected[a.ID+"/"+a.SHA256]=true}
 // Conservatively refuse cleanup planning while backups exist until
 // snapshot references can be reconciled by a dedicated recovery module.
 backups,e:=os.ReadDir(filepath.Join(root,"backups"))
 if e!=nil&&!os.IsNotExist(e){return nil,e}
 if len(backups)>0{return nil,fmt.Errorf("backups presentes: revisão necessária")}
 base:=filepath.Join(root,"packages")
 ids,e:=os.ReadDir(base);if os.IsNotExist(e){return []CleanupCandidate{},nil};if e!=nil{return nil,e}
 out:=[]CleanupCandidate{}
 for _,id:=range ids{
  if !id.IsDir()||!rnaID.MatchString(id.Name()){continue}
  versions,e:=os.ReadDir(filepath.Join(base,id.Name()));if e!=nil{return nil,e}
  for _,v:=range versions{
   if !v.IsDir()||!registryHash.MatchString(v.Name())||protected[id.Name()+"/"+v.Name()]{continue}
   var size int64
   e=filepath.WalkDir(filepath.Join(base,id.Name(),v.Name()),func(p string,d os.DirEntry,e error)error{
    if e!=nil{return e};if d.IsDir(){return nil}
    info,e:=d.Info();if e!=nil{return e};if !info.Mode().IsRegular(){return fmt.Errorf("entrada não regular")}
    size+=info.Size();return nil
   })
   if e!=nil{return nil,e}
   out=append(out,CleanupCandidate{id.Name(),v.Name(),size})
  }
 }
 sort.Slice(out,func(i,j int)bool{if out[i].ID==out[j].ID{return out[i].SHA256<out[j].SHA256};return out[i].ID<out[j].ID})
 return out,nil
}
