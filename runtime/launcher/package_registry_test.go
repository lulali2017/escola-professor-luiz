package main
import("testing";"strings")
func TestPlanRNAImport(t *testing.T){
 a:=RNAInfo{"calc","1.0.0",strings.Repeat("a",64)}
 for _,c:=range []struct{name string;current []RNAInfo; incoming RNAInfo;want string;bad bool}{
 {"new",nil,a,"new",false},
 {"duplicate",[]RNAInfo{a},a,"duplicate",false},
 {"conflict",[]RNAInfo{a},RNAInfo{"calc","1.0.0",strings.Repeat("b",64)},"conflict",false},
 {"upgrade",[]RNAInfo{a},RNAInfo{"calc","1.10.0",a.SHA256},"upgrade",false},
 {"downgrade",[]RNAInfo{a},RNAInfo{"calc","0.9.0",a.SHA256},"downgrade",false},
 {"large version",[]RNAInfo{a},RNAInfo{"calc","999999999999999999999999.0.0",a.SHA256},"upgrade",false},
 {"invalid hash",nil,RNAInfo{"calc","1.0.0","bad"},"",true},
 {"invalid version",nil,RNAInfo{"calc","1",a.SHA256},"",true},
 {"duplicate registry",[]RNAInfo{a,a},a,"",true},
 {"other app",[]RNAInfo{a},RNAInfo{"notes","1.0.0",a.SHA256},"new",false},
 }{t.Run(c.name,func(t *testing.T){got,e:=PlanRNAImport(c.current,c.incoming);if (e!=nil)!=c.bad||got!=c.want{t.Fatalf("got %q, %v; want %q, error=%v",got,e,c.want,c.bad)}})}
}
