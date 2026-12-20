# ovc

CLI local do appliance Openvcp. Compilar neste diretório com `go build -o bin/ovc ./cmd/ovc`. A CLI usa o Manager em 127.0.0.1:8082 e o Engine em /usr/libexec/openvcp/openvcp-engine. Não usa shell para executar operações.

| Comando | Resultado |
|---|---|
| ovc version | Versão da CLI |
| ovc health | Vida e prontidão do Manager |
| ovc preflight | Diagnóstico do compute |
| ovc metrics | Métricas locais no formato Prometheus |
| ovc machine status NOME | Estado da máquina |
| ovc container status NOME | Estado do container |
| ovc login USUÁRIO | Solicita senha sem eco em terminal |
| ovc nodes | Computes cadastrados e telemetria |
| ovc hosts | Inventário persistido |
| ovc tasks | Tarefas |
| ovc tasks statistics | Estatísticas das tarefas |
| ovc events | Eventos |
| ovc audit | Histórico administrativo |
| ovc logout | Exclui a sessão local |

As consultas administrativas exigem ADMIN. A sessão é armazenada no diretório de configuração do usuário em ovc/session com modo 0600. Logout não revoga cópias do token no servidor. Não usar diretórios compartilhados. A CLI não eleva privilégios.

Este é o repositório oficial da CLI do [appliance Openvcp](https://github.com/OpenVCP/openvcp). Faça alterações aqui e atualize a revisão usada pelo appliance após passar em `go test ./...` e `go vet ./...`.
