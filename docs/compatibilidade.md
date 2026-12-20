# Compatibilidade da CLI interna

A versão anterior concentrava execução, sessão e transporte em main.go. A entrada agora seleciona o perfil e encaminha as operações para os módulos em internal/commands, com validação e serialização compartilhadas.

| Interface anterior | Uso recomendado | Fonte e limites |
|---|---|---|
| version, health, preflight | sys version, sys health, sys preflight | Versão local, Manager e Engine respectivamente |
| metrics | metrics | Engine, Prometheus |
| machine ou mc | mc | Engine local, start em primeiro plano |
| container ou ct | ct | Engine local, force-stop agora exige --yes nas duas grafias |
| login, logout | auth login USUÁRIO, auth logout | Sessão local, senha sem eco |
| nodes | ns list | Resumo do Manager, nodes mantém JSON original |
| hosts | hosts | Manager, JSON |
| tasks, tasks statistics | task list, task statistics | Manager, JSON |
| events, audit | ev list, audit list | Manager, JSON |
| backup storage | bk storage | Somente Backup, capacidade local em JSON |

Nos dois perfis, use sys version, sys uptime, sys hostname get, hw cpu info e hw memory info. O Backup bloqueia as consultas ao Manager e os comandos do Engine. As listagens locais consultam o estado de cada definição e falham se o Engine falhar. As métricas ausentes ou de nós desconectados ficam em branco (—) na tabela e são omitidas em JSON e YAML.

Os comandos task list, ev list e audit list aceitam --limit de 1 a 500 e --output table, json ou yaml. Sem formato explícito mantêm o envelope JSON data. Com formato explícito retornam os registros diretamente.
