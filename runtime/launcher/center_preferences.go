package main
import("encoding/json";"fmt";"os";"path/filepath";"io")

type CenterPreference struct {
 ID string `json:"id"`
 Category string `json:"category"`
 Favorite bool `json:"favorite"`
}
func ValidateCenterPreferences(items []CenterPreference)error{
 if len(items)>1000{return fmt.Errorf("limite de aplicativos")}
 seen:=map[string]bool{}
 for _,p:=range items{
  if !rnaID.MatchString(p.ID)||seen[p.ID]{return fmt.Errorf("identificador inválido ou duplicado")}
  seen[p.ID]=true
  switch p.Category{case "games","accessories","education","development","system","other":default:return fmt.Errorf("categoria inválida")}
 }
 return nil
}
// Private data root; caller serializes writes across processes.
func SaveCenterPreferences(root string,items []CenterPreference)error{
 if e:=ValidateCenterPreferences(items);e!=nil{return e}
 if items==nil{items=[]CenterPreference{}}
 if e:=os.MkdirAll(root,0700);e!=nil{return e}
 f,e:=os.CreateTemp(root,"center-*.tmp");if e!=nil{return e}
 defer os.Remove(f.Name());defer f.Close()
 if e=json.NewEncoder(f).Encode(items);e!=nil{return e}
 if e=f.Sync();e!=nil{return e};if e=f.Close();e!=nil{return e}
 return os.Rename(f.Name(),filepath.Join(root,"center-preferences.json"))
}
func LoadCenterPreferences(root string)([]CenterPreference,error){
 f,e:=os.Open(filepath.Join(root,"center-preferences.json"))
 if os.IsNotExist(e){return []CenterPreference{},nil};if e!=nil{return nil,e};defer f.Close()
 b,e:=io.ReadAll(io.LimitReader(f,262145));if e!=nil{return nil,e}
 if len(b)>262144{return nil,fmt.Errorf("arquivo excede limite")}
 var items []CenterPreference
 if e=json.Unmarshal(b,&items);e!=nil{return nil,e}
 if e=ValidateCenterPreferences(items);e!=nil{return nil,e}
 return items,nil
}
