package main

type SetupAdvice struct {
 Priority string `json:"priority"`
 Message string `json:"message"`
}

// Advice uses measured facts only; no hardware upgrades are assumed compatible.
// packageMiB is the verified download plus extraction space requirement.
func RecommendSetup(h SetupHost, accelerator string, packageMiB int64) []SetupAdvice {
 out:=[]SetupAdvice{}
 add:=func(p,m string){out=append(out,SetupAdvice{p,m})}
 if h.RAMMiB<=0||h.AvailableMiB<0||h.AvailableMiB>h.RAMMiB||h.Cores<1{
  add("check","Diagnóstico incompleto: repetir medição antes de recomendar perfil.")
  return out
 }
 if h.AvailableMiB<1024{
  add("free","Fechar aplicativos não utilizados, salvar trabalhos e repetir diagnóstico.")
  add("check","Não iniciar VM enquanto a memória disponível for insuficiente.")
 }else if h.AvailableMiB<2560{
  add("free","Preferir perfil Lite ou Full conforme orçamento de memória.")
 }
 if h.RAMMiB<4096{
  add("optional","Consultar modelo da placa e capacidade máxima antes de considerar expansão de RAM.")
 }
 if packageMiB<=0{add("check","Obter tamanho verificado do pacote antes do download.")
 }else if h.FreeDiskMiB<packageMiB{add("check","Espaço insuficiente: escolher outro destino ou revisar arquivos manualmente.")}
 if accelerator=="tcg"{
  add("free","Emulação por software pode ser lenta. Comparar desempenho antes de aumentar recursos.")
  add("future","Avaliar execução nativa após verificar drivers, boot e backup.")
 }else if accelerator==""{
  add("check","Testar aceleradores QEMU antes de recomendar execução.")
 }
 if h.Cores==1{add("free","Usar um processador virtual e evitar tarefas simultâneas.")}
 add("check","Saúde do disco, temperatura, bateria e compatibilidade de upgrades exigem diagnóstico adicional.")
 return out
}
