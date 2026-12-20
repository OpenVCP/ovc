# ovc no appliance

1. [x] Separar perfis, comandos, cliente local e saída. Preservar comandos posicionais e documentar a confirmação obrigatória.
2. [x] Consultar máquinas, contêineres, nós, sistema e hardware. Validar recursos de criação local antes de chamar o Engine.
   - [x] Oferecer --limit e saídas em tabela, JSON e YAML para tarefas, eventos e auditoria.
3. [ ] Exercitar sessões e consultas com Manager e nós reais. Validar os limites de histórico contra PostgreSQL.
4. [ ] Integrar seleção de nó e rede após suporte no Engine e no Manager, com RBAC, idempotência e auditoria.
5. [ ] Adicionar autocompletar e planejamento de mudanças sem efeitos. Validar o ciclo de backup e restauração antes de expor comandos.

## Inventário HCI

- [x] Consultar dispositivos de bloco e interfaces locais em modo de leitura pelo perfil OpenVCP.
- [ ] Identificar disco de boot e interface de gestão antes de propor operações de escrita.
- [ ] Validar as operações SDS e SDN do [roadmap da organização](https://github.com/OpenVCP/.github/blob/main/ROADMAP.md) com drivers reais.
