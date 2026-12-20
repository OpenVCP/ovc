# ovc

CLI interna dos appliances OpenVCP e OpenVCP Backup, instalada em `/usr/bin/ovc`. Use `ovc mc --help` para máquinas e `ovc ct --help` para contêineres. Os nomes longos continuam aceitos por compatibilidade. Os comandos exigem a identidade do respectivo appliance em `/etc/os-release`. Essa conferência de ambiente não substitui as permissões do sistema. Compilar neste diretório com `go build -o bin/ovc ./cmd/ovc`. A CLI usa o Manager em 127.0.0.1:8082 e o Engine em /usr/libexec/openvcp/openvcp-engine. Não usa shell para executar operações.

| Comando | Resultado |
|---|---|
| ovc version | Versão da CLI |
| ovc health | Vida e prontidão do Manager |
| ovc preflight | Diagnóstico do compute |
| ovc metrics | Métricas locais no formato Prometheus |
| ovc mc status NOME | Estado da máquina |
| ovc ct status NOME | Estado do container |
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
ovc mc create demo alpine 1 960
ovc mc start demo
```

O primeiro comando grava a definição com uma vCPU e 960 MiB. O segundo acompanha a console até a saída da máquina. Em outro terminal use `ovc mc status demo`, `ovc mc pause demo`, `ovc mc resume demo` ou `ovc mc shutdown demo`. O último solicita desligamento ACPI. Confirme o resultado pelo estado, pois a resposta depende do sistema convidado.

Para o perfil local LXC, o administrador prepara o rootfs com IDs mapeados e registra a definição com `ovc ct create NOME`. Use `start`, `status` e `shutdown` para o ciclo normal. `ovc ct force-stop NOME --yes` interrompe imediatamente o contêiner e pode perder dados.

O argumento opcional final de `ovc mc create` aloca um arquivo RAW esparso de 16 a 1048576 MiB para dados. Use `ovc mc create demo alpine 1 960 64` para 64 MiB. A capacidade lógica não reserva espaço físico. O dispositivo é apresentado ao convidado via VirtIO sem formatação.

## OpenVCP Backup

A mesma CLI Linux x86_64 identifica o appliance por `ID=openvcp-backup`. Nesse perfil, `ovc backup storage` consulta a capacidade do sistema de arquivos de `/var/lib/openvcp-backup`. A consulta não verifica a integridade das cópias. Os comandos de computação e as sessões do Manager ficam indisponíveis nesse perfil.

## Consultas e criação por opções

Use a CLI no terminal interno Linux x86_64. Os comandos abaixo pressupõem uma imagem local chamada alpine. O disco de 20 GiB é opcional. Os parâmetros --node e --network ainda são recusados.

```sh
ovc mc create demo --image alpine --cpu 1 --memory 960 --disk 20G
ovc mc list --output json
ovc ct list --output yaml
ovc auth login admin
ovc ns list
ovc auth logout
ovc sys uptime
ovc sys hostname get
ovc hw cpu info
ovc hw memory info
```

As três listagens acima e as consultas de uptime, hostname e hardware aceitam --output table, json ou yaml no fim do comando. A tabela é o padrão. No Backup use também `ovc bk storage`.

Veja a [matriz de compatibilidade](docs/compatibilidade.md) e o [plano de evolução](ROADMAP.md).
