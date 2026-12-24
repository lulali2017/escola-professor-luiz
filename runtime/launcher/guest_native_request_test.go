package main
import (
 "reflect"
 "testing"
)
func TestNativeGuestArguments(t *testing.T){
 cases:=[]struct{r GuestNativeRequest;want []string}{
 {GuestNativeRequest{Action:"create-disk",Base:"debian"},[]string{"--create-disk","debian"}},
 {GuestNativeRequest{Action:"install-guest",Base:"alpine",Profile:"lite",RAMMiB:512,CPUs:1},[]string{"--install-guest","alpine","lite","512","1"}},
 {GuestNativeRequest{Action:"start-guest",Base:"debian",Profile:"plus",RAMMiB:2048,CPUs:2},[]string{"--start-guest","debian","plus","2048","2"}},
 {GuestNativeRequest{Action:"shell",Base:"debian"},nil},
 {GuestNativeRequest{Action:"create-disk",Base:"../debian"},nil},
 {GuestNativeRequest{Action:"create-disk",Base:"debian",CPUs:1},nil},
 {GuestNativeRequest{Action:"start-guest",Base:"debian",Profile:"lite",RAMMiB:513,CPUs:1},nil},
 {GuestNativeRequest{Action:"start-guest",Base:"debian",Profile:"--help",RAMMiB:512,CPUs:1},nil},
 {GuestNativeRequest{Action:"start-guest",Base:"debian",Profile:"lite",RAMMiB:512,CPUs:257},nil},
 }
 for _,c:=range cases{
 got,e:=NativeGuestArguments(c.r)
 if c.want==nil{if e==nil{t.Errorf("accepted invalid request: %+v",c.r)};continue}
 if e!=nil||!reflect.DeepEqual(got,c.want){t.Errorf("request %+v: got %v, %v",c.r,got,e)}
 }
}
