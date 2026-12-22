package main
import("os";"path/filepath";"fmt";"encoding/json";"time")

// BackupRegistry creates a separate validated snapshot, never overwriting a backup.
// Caller must serialize maintenance with installation and use a private trusted root.
func BackupRegistry(root string)(string,error){
 items,e:=LoadRegistry(root);if e!=nil{return "",e}
 if _,e=os.Stat(filepath.Join(root,"registry.json"));e!=nil{return "",e}
 dir:=filepath.Join(root,"backups")
 if e=os.MkdirAll(dir,0700);e!=nil{return "",e}
 b,e:=json.MarshalIndent(items,"","  ");if e!=nil{return "",e}
 f,e:=os.CreateTemp(dir,"registry-"+time.Now().UTC().Format("20060102T150405")+"-*.json");if e!=nil{return "",e}
 ok:=false;defer func(){f.Close();if !ok{os.Remove(f.Name())}}()
 if _,e=f.Write(b);e!=nil{return "",e};if e=f.Sync();e!=nil{return "",e};if e=f.Close();e!=nil{return "",e}
 ok=true;return f.Name(),nil
}

// RestoreRegistrySnapshot requires explicit confirmation and checks package directories.
// It does not restore personal files or verify the contents of extracted packages.
func RestoreRegistrySnapshot(root,name string,confirmed bool)error{
 if !confirmed{return fmt.Errorf("confirmação necessária")}
 if !filepath.IsLocal(name)||filepath.Base(name)!=name||filepath.Ext(name)!=".json"{return fmt.Errorf("nome inválido")}
 p:=filepath.Join(root,"backups",name)
 st,e:=os.Lstat(p);if e!=nil{return e};if !st.Mode().IsRegular()||st.Size()>registryLimit{return fmt.Errorf("backup inválido")}
 b,e:=os.ReadFile(p);if e!=nil{return e}
 var items []RNAInfo
 if e=json.Unmarshal(b,&items);e!=nil{return e};if items==nil{return fmt.Errorf("backup inválido")}
 if e=checkRegistry(items);e!=nil{return e}
 for _,x:=range items{st,e:=os.Lstat(filepath.Join(root,"packages",x.ID,x.SHA256));if e!=nil||!st.IsDir(){return fmt.Errorf("pacote ausente: %s",x.ID)}}
 return SaveRegistry(root,items)
}
