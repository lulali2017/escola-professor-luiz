package main
import("os";"path/filepath";"sort";"encoding/json";"io")

type CenterApp struct {
 ID string `json:"id"`
 Version string `json:"version"`
 Name string `json:"name"`
 Status string `json:"status"`
}
// ListCenterApps returns metadata only, never launches apps or exposes paths.
// root must be a trusted private directory.
func ListCenterApps(root string)([]CenterApp,error){
 items,e:=LoadRegistry(root);if e!=nil{return nil,e}
 out:=make([]CenterApp,0,len(items))
 for _,x:=range items{
  a:=CenterApp{x.ID,x.Version,x.ID,"unavailable"}
  dir:=filepath.Join(root,"packages",x.ID,x.SHA256)
  st,e:=os.Lstat(dir)
  if e==nil&&st.IsDir(){
   p:=filepath.Join(dir,"manifest.json")
   st,e:=os.Lstat(p)
   if e==nil&&st.Mode().IsRegular()&&st.Size()<=65536{
    f,e:=os.Open(p)
    if e==nil{
     b,e:=io.ReadAll(io.LimitReader(f,65537));f.Close()
     var m struct{Format,ID,Name,Version,Entry string}
     if e==nil&&len(b)<=65536&&json.Unmarshal(b,&m)==nil&&m.Format=="renasce-app"&&m.ID==x.ID&&m.Version==x.Version&&len(m.Name)>0&&len(m.Name)<=100&&rnaEntry.MatchString(m.Entry){
      entry,e:=os.Lstat(filepath.Join(dir,filepath.FromSlash(m.Entry)))
      if e==nil&&entry.Mode().IsRegular(){a.Name=m.Name;a.Status="present"}
     }
    }
   }
  }
  out=append(out,a)
 }
 sort.Slice(out,func(i,j int)bool{if out[i].Name==out[j].Name{return out[i].ID<out[j].ID};return out[i].Name<out[j].Name})
 return out,nil
}
