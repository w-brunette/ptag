package web
import ("os";"testing";"strings";"github.com/w-brunette/ptag/src/internal/admin")
func TestPreviewReceipts(t *testing.T){
var b strings.Builder
p:=adminPage{Screen:"recebimentos",Start:"2026-12-01",End:"2026-12-31",Page:1,Metrics:admin.Metrics{Revenue:10980},Receipts:[]admin.CustomerReceipt{{Email:"ana@example.com",Payments:2,Amount:9990},{Email:"pedro@example.com",Payments:1,Amount:990}}}
if err:=page.ExecuteTemplate(&b,"page.html",view{SignedIn:true,Admin:&p});err!=nil{t.Fatal(err)}
if err:=os.WriteFile("/private/tmp/ptag-receita.rBrhMn0u/index.html",[]byte(strings.ReplaceAll(b.String(),"/static/","")),0600);err!=nil{t.Fatal(err)}
}
