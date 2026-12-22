# RENASCE Window — contrato proposto 0.1

Objetivo: janela nativa para aplicativos web locais, com modo flutuante e sempre por cima, sem depender de uma janela do navegador externo.

## Interface planejada
RENASCE.window.setAlwaysOnTop(boolean)
RENASCE.window.setBounds({x,y,width,height})
RENASCE.window.setResizable(boolean)
RENASCE.window.minimize()
RENASCE.window.close()

## Implementação por plataforma
Windows: janela Win32 e SetWindowPos(HWND_TOPMOST/HWND_NOTOPMOST); conteúdo via motor web embarcado, por exemplo WebView2 com distribuição fixa compatível ou outro motor redistribuível.
Linux X11: janela nativa com _NET_WM_STATE_ABOVE, sujeita ao gerenciador de janelas. Wayland: suporte depende do compositor.
macOS: NSWindow.level e WKWebView, dependente das APIs do sistema.

## Launcher
runtime/engine/<GOOS>-<GOARCH>/renasce-engine[.exe] recebe URL local como primeiro argumento.
Futuro manifesto por aplicativo: window.width, height, resizable, alwaysOnTop, floating. A configuração deve ser validada pelo motor; páginas externas não recebem acesso às APIs privilegiadas.

## Limitações
Contrato somente; não há binário nem API ativa. WebView2 fixo aumenta tamanho do pacote e não garante suporte a Windows antigos. Sempre por cima não significa sobre telas protegidas ou todos os modos de tela cheia. Testar consumo, permissões e compatibilidade antes de distribuir.
