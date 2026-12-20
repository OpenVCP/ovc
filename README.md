# ovc · CLI interna do OpenVCP

[![Testes da CLI](https://github.com/OpenVCP/ovc/actions/workflows/ci.yml/badge.svg)](https://github.com/OpenVCP/ovc/actions/workflows/ci.yml)
[Appliance](https://github.com/OpenVCP/openvcp) · [Backup](https://github.com/OpenVCP/openvcp-backup) · [Compatibilidade](docs/compatibilidade.md) · [Roadmap](ROADMAP.md)

A **ovc** é o terminal de administração dos appliances OpenVCP, OpenCCP, OpenVCP Backup e OpenVCP Observability. O binário Go fica em `/usr/bin/ovc` no appliance Alpine Linux x86_64. Execute os comandos dentro do appliance que deseja consultar. A CLI não oferece cliente remoto para estações de trabalho.

## Primeira consulta

Estes comandos funcionam em todos os perfis e não alteram a configuração.

```sh
ovc --help
ovc sys version
ovc sys hostname get
ovc sys uptime
ovc hw cpu info
ovc hw memory info --output json
```

A versão é a da CLI. A consulta de CPU mostra a arquitetura e as CPUs visíveis ao processo. A memória total e disponível é expressa em bytes e o tempo de atividade em segundos.

| O que você quer fazer | Comando de entrada | Perfil |
|---|---|---|
| Consultar o sistema e o hardware | `ovc sys --help`, `ovc hw --help` | Ambos |
| Administrar máquinas locais | `ovc mc --help` | OpenVCP |
| Administrar contêineres locais | `ovc ct --help` | OpenVCP |
| Ver nós, hosts e histórico | `ovc auth --help`, `ovc ns --help` | OpenVCP com Manager |
| Consultar espaço para cópias | `ovc bk storage` | OpenVCP Backup |

## Perfis de appliance

A CLI identifica o appliance pelo `/etc/os-release` e libera apenas o conjunto de comandos do perfil. Perfis desconhecidos são recusados e comandos de outro perfil recebem recusa explícita — nunca silenciosa.

| ID | Perfil | Superfície entregue |
|---|---|---|
| `openvcp` | OpenVCP | Computação: máquinas, contêineres, nós, Manager, pools, switches e discos |
| `openccp` | OpenCCP | Cloud multi-tenant planejado; `NOT_IMPLEMENTED` até o v0.1.0 (Cloud Foundation) |
| `openvcp-backup` | OpenVCP Backup | Proteção de dados: `ovc bk storage`, sistema e hardware |
| `openvcp-observability` | OpenVCP Observability | Appliance em desenvolvimento; consultas de sistema e hardware |

Em todos os perfis permanecem `ovc version`, `ovc hw cpu info`, `ovc hw memory info`, `ovc sys uptime` e `ovc sys hostname get`. Somente o OpenCCP terá multi-tenancy; a hierarquia de recursos e os namespaces estão no [roadmap do OpenCCP](https://github.com/OpenVCP/openccp/blob/main/ROADMAP.md).

## Inventário local de armazenamento e rede

No perfil OpenVCP, consulte o kernel sem abrir discos ou modificar a rede. Para `info`, use o nome retornado por `list`. O exemplo pressupõe o disco vda do perfil UEFI instalado e a interface de loopback lo.

```sh
ovc st disk list
ovc st disk info vda --output json
ovc net interface list --output yaml
ovc net interface info lo
```

A consulta de blocos lê /sys/block e pode incluir dispositivos virtuais, loop e discos do sistema. sizeBytes representa o tamanho lógico em bytes. readOnly informa a restrição de escrita do kernel. Uma linha na lista não autoriza reaproveitar o dispositivo como OSD. A consulta de interfaces lê índice, estado operacional e MTU em /sys/class/net. O estado unknown é preservado.

O gerenciamento de pools Ceph e de redes distribuídas está no [roadmap HCI](https://github.com/OpenVCP/.github/blob/main/ROADMAP.md).

## Máquinas locais

Use a conta dedicada com acesso a KVM e ao diretório de definições. O administrador precisa instalar a imagem de boot em `/usr/share/openvcp/images/IMAGEM`. O exemplo pressupõe uma imagem chamada `alpine`.

```sh
ovc sys preflight
ovc mc create servidor01 --image alpine --cpu 2 --memory 2048 --disk 20G
ovc mc list
ovc mc start servidor01
```

A criação grava a definição. O início mantém a console em primeiro plano. Em outro terminal, consulte ou controle a máquina.

```sh
ovc mc status servidor01
ovc mc pause servidor01
ovc mc resume servidor01
ovc mc shutdown servidor01
```

O desligamento solicita ACPI ao convidado. Confira o resultado com `ovc mc status servidor01`.

| Parâmetro de criação | Valores aceitos |
|---|---|
| Nome e imagem | 1 a 63 caracteres ASCII, primeiro alfanumérico, demais alfanuméricos, hífen ou sublinhado |
| `--cpu` | 1 a 16 vCPUs |
| `--memory` | 256 a 32768 MiB |
| `--disk` | Opcional, 16 a 1048576 MiB ou inteiro de 1G a 1024G. 20G equivale a 20480 MiB |

O boot é direto em memória. O disco opcional é um arquivo RAW esparso para dados, apresentado sem formatação. A capacidade lógica não reserva espaço físico. A criação local recusa `--network` e `--node`.

A forma posicional equivalente é `ovc mc create servidor01 alpine 2 2048 20480`. Escolha uma das duas formas. O alias `machine` equivale a `mc`.

## Contêineres locais

Prepare antes o sistema de arquivos raiz com os IDs mapeados para o perfil LXC sem privilégios. O comando de criação registra a definição do contêiner.

```sh
ovc ct create web01
ovc ct start web01
ovc ct list --output yaml
ovc ct status web01
ovc ct shutdown web01
```

**Risco de perda de dados.** Se o desligamento normal falhar, `ovc ct force-stop web01 --yes` interrompe a carga imediatamente. A confirmação também é obrigatória com o alias `container`.

## Manager e histórico

O Manager precisa responder em `127.0.0.1:8082`. Use `ovc sys health` para verificar vida e prontidão. O comando `ovc metrics` lê métricas locais do Engine em formato Prometheus.

Para consultas administrativas, substitua USUARIO pela sua conta com papel ADMIN. A senha é solicitada sem eco no terminal.

```sh
ovc auth login USUARIO
ovc ns list
ovc hosts
ovc task list --limit 10 --output table
ovc task statistics
ovc ev list --limit 25 --output yaml
ovc audit list --limit 50 --output json
ovc auth logout
```

- `ns list` resume os nós cadastrados. As métricas aparecem apenas quando observadas em nós ONLINE. Use `ovc nodes` para obter a resposta original.
- `hosts` consulta o inventário persistido. `task statistics` retorna o resumo de tarefas do Manager.
- `task list`, `ev list` e `audit list` aceitam `--limit` de 1 a 500, com os registros mais recentes primeiro. Os limites padrão são 50 tarefas, 100 eventos e 100 registros de auditoria.
- A sessão fica em `$XDG_CONFIG_HOME/ovc/session` ou `$HOME/.config/ovc/session`, com modo 0600. O logout remove a sessão local. Cópias do token continuam sujeitas à validade no servidor.

## Formatos para automação

Use `--output table`, `--output json` ou `--output yaml` após o comando nas consultas indicadas abaixo.

| Consultas | Sem `--output` | Com JSON ou YAML explícito |
|---|---|---|
| `st disk list`, `st disk info NOME`, `net interface list`, `net interface info NOME` | Tabela | Lista de dispositivos |
| `mc list`, `ct list`, `ns list` | Tabela | Lista de registros |
| `sys uptime`, `sys hostname get`, `hw cpu info`, `hw memory info` | Tabela | Lista com um registro |
| `task list`, `ev list`, `audit list` | Objeto JSON com campo `data` | Lista de registros sem o envelope |

A opção `--limit` sozinha preserva o envelope do histórico. Os aliases antigos `tasks`, `events` e `audit` continuam disponíveis sem opções. Em scripts, verifique o código de saída antes de consumir os dados. Erros são enviados para stderr.

## OpenVCP Backup

```sh
ovc bk storage
```

O alias `ovc backup storage` produz o mesmo JSON com `path`, `availableBytes` e `totalBytes` para o sistema de arquivos de `/var/lib/openvcp-backup`. Essa consulta mede capacidade. A integridade das cópias precisa ser verificada separadamente. O perfil Backup bloqueia o Engine de computação e as sessões do Manager.

## Desenvolvimento

Faça alterações neste repositório. A compilação é restrita a Linux amd64. A execução verifica o ID `openvcp`, `openccp`, `openvcp-backup` ou `openvcp-observability` em `/etc/os-release`. As permissões do sistema continuam obrigatórias. A CLI chama `/usr/libexec/openvcp/openvcp-engine` diretamente, sem shell ou elevação de privilégios.

```sh
go mod verify
go vet ./...
go test ./...
CGO_ENABLED=0 go build -trimpath -o bin/ovc ./cmd/ovc
```

Após validar a revisão, atualize a referência fixada nos repositórios dos appliances. Consulte a [matriz de comandos anteriores](docs/compatibilidade.md) antes de migrar scripts.

## VCPUI e drivers locais

Execute `ovc tui` para abrir o painel de terminal. Digite o número da página e Enter. Use r para atualizar e q para sair. `ovc tui --once` imprime a visão do sistema. A variável NO_COLOR desativa as cores Mineral Iris. No Backup, o menu se limita a sistema e datastore.

No OpenVCP, entre com `ovc auth login USUARIO` para consultar nós, pools, switches e proteção de discos. Os comandos abaixo exigem o Manager com o serviço de drivers e a auditoria SQL. A criação altera o appliance e exige confirmação explícita.

```sh
ovc st pool create dados --yes
ovc st pool list --output json
ovc net switch create lab --yes
ovc net switch list
```

Cada nome tem de 1 a 10 caracteres, começa com letra minúscula e aceita a-z, dígitos e hífen. O pool é um diretório local. A bridge Linux ovcp-lab é isolada, sem uplink, DHCP ou NAT. A listagem de discos não libera escrita. Inspecione o estado e a auditoria se a criação falhar. Estes comandos ainda não provisionam volumes Ceph ou redes OVN.
