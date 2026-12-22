package main

import ("strings"; "fmt"; "regexp")

var registryHash=regexp.MustCompile("^[a-f0-9]{64}$")

// Compare numeric version segments without integer overflow.
func compareRNAVersion(a,b string) int {
 x,y:=strings.Split(a,"."),strings.Split(b,".")
 for i:=0;i<3;i++ {
  p,q:=strings.TrimLeft(x[i],"0"),strings.TrimLeft(y[i],"0")
  if len(p)<len(q){return -1};if len(p)>len(q){return 1}
  if p<q{return -1};if p>q{return 1}
 }
 return 0
}

// PlanRNAImport only classifies; it never writes or executes a package.
// The caller must validate the package and load a trusted registry.
func PlanRNAImport(current []RNAInfo,incoming RNAInfo)(string,error){
 valid:=func(x RNAInfo)bool{return rnaID.MatchString(x.ID)&&rnaVersion.MatchString(x.Version)&&registryHash.MatchString(x.SHA256)}
 if !valid(incoming){return "",fmt.Errorf("identidade inválida")}
 seen:=map[string]bool{}
 decision:="new"
 for _,x:=range current{
  if !valid(x)||seen[x.ID]{return "",fmt.Errorf("cadastro inválido")}
  seen[x.ID]=true
  if x.ID!=incoming.ID{continue}
  cmp:=compareRNAVersion(incoming.Version,x.Version)
  switch {
  case cmp==0 && incoming.SHA256==x.SHA256:decision="duplicate"
  case cmp==0:decision="conflict"
  case cmp>0:decision="upgrade"
  default:decision="downgrade"
  }
 }
 return decision,nil
}
