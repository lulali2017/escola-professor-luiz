package main

import "fmt"

// PortableTarget identifies a supported distribution, not a compatibility guarantee.
func PortableTarget(osName, arch string) (string,error) {
 switch osName+"/"+arch {
 case "windows/amd64","windows/386","linux/amd64","linux/386","linux/arm64","darwin/amd64","darwin/arm64":
  return osName+"-"+arch,nil
 default:
  return "",fmt.Errorf("distribuição indisponível para %s/%s",osName,arch)
 }
}
