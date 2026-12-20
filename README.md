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

## Máquinas locais

Execute como a conta dedicada do appliance com acesso a KVM. A imagem precisa estar provisionada em `/usr/share/openvcp/images/IMAGEM` pelo administrador. A definição não contém credenciais nem argumentos livres. O perfil inicial é de boot direto em memória, sem discos e sem rede.

```sh
ovc machine create demo alpine 1 960
ovc machine start demo
```

O primeiro comando grava a definição com uma vCPU e 960 MiB. O segundo acompanha a console até a saída da máquina. Em outro terminal use `ovc machine status demo`, `ovc machine pause demo`, `ovc machine resume demo` ou `ovc machine shutdown demo`. O último solicita desligamento ACPI. Confirme o resultado pelo estado, pois a resposta depende do sistema convidado.

Para o perfil local LXC, o administrador prepara o rootfs com IDs mapeados e registra a definição com `ovc container create NOME`. Use `start`, `status` e `shutdown` para o ciclo normal. `force-stop` interrompe imediatamente o contêiner e pode perder dados.

O argumento opcional final de `machine create` aloca um arquivo RAW esparso de 16 a 1048576 MiB para dados. Use `ovc machine create demo alpine 1 960 64` para 64 MiB. A capacidade lógica não reserva espaço físico. O dispositivo é apresentado ao convidado via VirtIO sem formatação.
