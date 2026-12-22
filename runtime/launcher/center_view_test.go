package main

import "testing"

func TestCenterViewEmpty(t *testing.T){
 root:=t.TempDir()
 for _,category:=range []string{"all","games","accessories"}{
  items,err:=BuildCenterView(root,"",category,false)
  if err!=nil{t.Fatal(err)}
  if len(items)!=0{t.Fatal("catálogo vazio não deve inventar aplicativos")}
 }
}
