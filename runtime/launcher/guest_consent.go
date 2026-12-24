package main

import (
 "bufio"
 "fmt"
 "io"
 "strings"
)

// ConfirmDiskCreation must use a trusted local console, never HTTP input.
// The caller must own console input exclusively while asking.
func ConfirmDiskCreation(in *bufio.Reader,out io.Writer,base string) bool {
 var size string
 switch base {case "debian":size="8 GiB";case "alpine":size="4 GiB";default:return false}
 if _,e:=fmt.Fprintf(out,"Criar disco virtual RENASCE %s (%s)? Nenhum disco existente será substituído.\nDigite CRIAR %s para confirmar: ",base,size,strings.ToUpper(base));e!=nil{return false}
 line,e:=in.ReadSlice('\n')
 if e!=nil{return false}
 return strings.TrimRight(string(line),"\r\n")=="CRIAR "+strings.ToUpper(base)
}
