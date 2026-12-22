package web
import (
 "testing"
 "os"
 "strings"
 "github.com/w-brunette/ptag/src/internal/config"
)
func TestLocalPixCheck(t *testing.T){
 data,err:=os.ReadFile("../../../.env")
 if err!=nil{t.Fatal(err)}
 for _,line:=range strings.Split(string(data),"\n"){
 k,v,ok:=strings.Cut(line,"=")
 if ok && !strings.HasPrefix(k,"#"){t.Setenv(k,strings.Trim(v,"\"'"))}
 }
 cfg,err:=config.Load()
 if err!=nil{t.Fatal(err)}
 var b strings.Builder
 err=page.ExecuteTemplate(&b,"subscription",accountView{Checkout:checkout{Enabled:cfg.Pix.Key!="" && cfg.AdminEmail!=""}})
 if err!=nil || !strings.Contains(b.String(),`value="assinar">Gerar QR Code Pix`){t.Fatal("Pix desabilitado")}
}
