package main

import "strings"

type CenterViewItem struct {
 CenterApp
 Category string `json:"category"`
 Favorite bool `json:"favorite"`
}

// BuildCenterView combines installed package metadata and saved preferences.
// It does not install, remove or execute packages.
func BuildCenterView(root,query,category string,favoritesOnly bool)([]CenterViewItem,error){
 apps,e:=ListCenterApps(root);if e!=nil{return nil,e}
 prefs,e:=LoadCenterPreferences(root);if e!=nil{return nil,e}
 byID:=make(map[string]CenterPreference,len(prefs))
 for _,p:=range prefs{byID[p.ID]=p}
 q:=strings.ToLower(strings.TrimSpace(query))
 out:=make([]CenterViewItem,0,len(apps))
 for _,a:=range apps{
  p,ok:=byID[a.ID];if !ok{p.Category="other"}
  if category!=""&&category!="all"&&p.Category!=category{continue}
  if favoritesOnly&&!p.Favorite{continue}
  if q!=""&&!strings.Contains(strings.ToLower(a.Name+" "+a.ID),q){continue}
  out=append(out,CenterViewItem{a,p.Category,p.Favorite})
 }
 return out,nil
}
