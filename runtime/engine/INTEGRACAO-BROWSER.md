# Integração RENASCE Browser / Runtime
Status: proposta, código Alpha 035 ainda não inspecionado.
Artefato identificado no histórico: RENASCE-Browser-Alpha035-Experimental.zip.
Priorizar reaproveitamento de Rust/Tauri 2/WebView2. Manter launcher Go como alternativa até validar integração.
## Interface candidata
Usar API Tauri 2 getCurrentWindow().setAlwaysOnTop(boolean) em janelas locais confiáveis, com capability core:window:allow-set-always-on-top. Não conceder permissões nativas a páginas externas do navegador.
Adaptar SDK RENASCE.window apenas após verificar configuração e código existentes.
## Testes de aceitação
Abrir janela local, ativar/desativar topmost, alternar para outro programa, minimizar/restaurar, testar offline e sem ferramentas de desenvolvimento instaladas. Verificar consumo de RAM e dependências WebView2. Testar separadamente cada plataforma.
Não substituir arquivos Alpha 035 sem revisão. Solicitar ZIP original para integração efetiva.
