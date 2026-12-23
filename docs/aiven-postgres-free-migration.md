# Migração do Aiven MySQL Free para PostgreSQL Free

## Decisão

O plano gratuito do Aiven for MySQL será encerrado em **21 de dezembro de 2026**. O destino escolhido é o **Aiven for PostgreSQL Free**; este plano de trabalho não inclui upgrade pago.

Segundo a documentação oficial do Aiven, o PostgreSQL Free não exige cartão e não tem prazo de expiração. Seus limites incluem nó único, 1 CPU, 1 GB de RAM, 1 GB de disco, máximo de 20 conexões, sem SLA de 99,99%. Serviços gratuitos podem ser desligados quando ficam sem atividade contínua e podem ser ligados novamente. Confirme disponibilidade e elegibilidade na conta antes de iniciar.

Referências oficiais:

- [Opções para o fim do Aiven MySQL Free](https://aiven.io/docs/products/mysql/howto/mysql-free-tier-migration-options)
- [Limites do Aiven PostgreSQL Free](https://aiven.io/docs/products/postgresql/concepts/pg-free-tier)
- [Migração MySQL para PostgreSQL com pgloader](https://aiven.io/docs/products/mysql/howto/migrate-to-postgresql)

## Impacto no backend

O projeto usava driver, placeholders SQL e migrations específicos de MariaDB. O suporte PostgreSQL muda esses componentes e o ambiente Docker local. Alterar apenas o host e a porta não é suficiente.

O backend usa pool limitado a 10 conexões para deixar espaço dentro do limite de 20 conexões do plano gratuito. A aplicação usa `DB_SSL_MODE=require` em produção.

Para o serviço Aiven atual `pg-12207f21`, o Console informa a porta externa `28159`; a porta padrão `5432` é usada localmente, não nessa conexão.

## Sequência da migração integral (não escolhida)

1. **Criar o serviço PostgreSQL Free** no Console Aiven e guardar os dados de conexão em variáveis seguras do Render. Não coloque credenciais no repositório, issue ou logs.
2. **Fazer backup do MySQL** e validar que o arquivo pode ser lido. Não desligue nem apague o serviço atual.
3. **Testar a conversão numa cópia** com `pgloader`; conferir tabelas, constraints e contagens de linhas.
4. **Planejar uma janela de corte.** Para evitar perder escritas entre exportação e troca do backend, suspenda temporariamente as operações que escrevem no banco e faça a carga final.
5. **Preservar `schema_migrations`.** O backend precisa dessa tabela para reconhecer as migrations já executadas. Confira que os nomes e versões migraram antes de iniciar a nova versão da API.
6. **Configurar e implantar** o backend PostgreSQL em staging ou com acesso controlado. As variáveis usadas são `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD` e `DB_SSL_MODE=require`.
7. **Validar** `GET /health`, login, criação/leitura de instituição, estudante, matrícula, grupo, autorização por instituição e histórico de eventos.
8. **Retomar as escritas** somente após validar dados e fluxos. Mantenha o MySQL e o backup até confirmar a aplicação em PostgreSQL.

## Usar pgloader com segurança

Aiven recomenda `pgloader` e exige TLS nas conexões dos serviços. Teste primeiro com uma cópia dos dados e siga a documentação oficial. As URLs de conexão contêm credenciais: evite colocá-las diretamente na linha de comando, pois podem ficar visíveis no histórico ou na lista de processos. Use um arquivo local protegido, fora do Git, e remova-o após a migração.

As colunas booleanas MySQL (`TINYINT(1)`) devem ser convertidas para booleanas PostgreSQL, conforme as regras de conversão do Aiven. Verifique a coluna `super_admin` e os valores `NULL` de datas antes da carga.

Não execute a API contra o novo banco antes de a carga de dados e a tabela `schema_migrations` estarem prontas. O processo de deploy não substitui backup, teste de restauração ou reconciliação de dados.

## Verificação do destino gratuito

- Espaço usado menor que 1 GB, com margem para crescimento e backups.
- Até 20 conexões simultâneas; uma única instância da API usa no máximo 10 pelo pool.
- Atividade necessária para evitar desligamento por inatividade.
- Sem SLA de 99,99%; manter backup exportado e plano de restauração independente.

## Estado confirmado em 21 de dezembro de 2026

- O serviço PostgreSQL Free `pg-12207f21` foi criado no plano `Free-1-1gb` e está no estado `Powered off`.
- O serviço MySQL antigo `mysql-184b9cd0` também está `Powered off`.
- O Console Aiven bloqueia ligar o MySQL Free aposentado e informa que não existem planos Free do MySQL: é necessário usar um plano pago ou migrar os dados.
- A página de backups do MySQL ainda lista snapshots:
  - dois backups completos confirmados no Console;
  - último backup em 30/11/2026 às 15:50 UTC;
  - backup anterior em 29/11/2026 às 15:50 UTC;
  - aproximadamente 838 MB armazenados no total.
- Esses snapshots são backups mantidos pela Aiven, não arquivos `mysqldump` já exportados para o computador.
- A interface de **Fork service** foi inspecionada em 23/12/2026. A Aiven informou: “Forking is not available on free tier plans.”
- O Console também informou que o trial da plataforma terminou e pediu dados de cobrança.
- Não há opção de baixar um dump SQL nessa página de backups. A existência dos snapshots não fornece, por si só, uma cópia exportável.
- Não foi iniciado e confirmado um método de restauração ou exportação desses snapshots.
- Não executar `pgloader`, alterar credenciais do Render ou remover o MySQL antes de haver uma cópia restaurável dos dados e uma validação completa.

O bloqueio para uma migração integral é obter gratuitamente uma cópia restaurável dos dados do MySQL antigo. A preparação PostgreSQL do backend já está mergeada.

## Estado após o prazo oficial

A documentação oficial da Aiven afirma que, em 21/12/2026, os serviços MySQL Free restantes seriam desligados e seus dados e backups excluídos. Em 23/12/2026, porém, a página Backups ainda exibia configuração de backup, 838 MB armazenados, backup mais recente “23 days ago”, mais antigo “25 days ago” e um snapshot completo visível de 279,5 MiB, datado de 30/11/2026 às 15:50 UTC.

Essa visibilidade não comprova que os dados possam ser exportados ou restaurados sem custo. Ao inspecionar **Fork service**, a Aiven informou que forks não estão disponíveis em planos Free; nenhum fork foi criado e nenhuma cobrança ou alteração de plano foi feita.

## Decisão operacional confirmada em 23 de dezembro de 2026

O usuário confirmou a migração **schema-only**, sem importar os dados históricos do MySQL. O caminho aprovado é aplicar as migrations PostgreSQL do repositório a um banco PostgreSQL vazio e inicializar os dados necessários novamente.

- Não executar `pgloader` nem importar dados do MySQL antigo.
- Os registros históricos do MySQL não estarão no PostgreSQL; os dados necessários deverão ser recriados.
- A migração do esquema e a alteração de configuração/deploy de produção ainda não foram executadas por esta decisão.
- Os logs do Render em 23/12/2026 mostram `DB_HOST` apontando para o host MySQL aposentado (`mysql-184b9cd0-...`), que falha na resolução DNS; por isso o backend não inicia e a tela de estudantes mostra o backend offline.
- O host PostgreSQL mostrado no Console é `pg-12207f21-thiago-d5c4.a.aivencloud.com`, na porta `28159`; esses valores estão no `render.yaml`. Sincronize essa configuração no Render e confirme `DB_NAME=defaultdb`, `DB_USER=avnadmin`, `DB_SSL_MODE=require` e que `DB_PASSWORD` contém a senha do PostgreSQL, não a do MySQL.
- Antes de aplicar migrations em produção, verificar se o PostgreSQL de destino já contém dados e fazer backup do destino. Não limpar nem recriar um banco existente.
- Validar a API e preparar os dados iniciais necessários antes de direcionar tráfego de produção ao PostgreSQL.
- Não adicionar dados de conexão ou credenciais ao repositório. Não fazer upgrade nem iniciar serviço pago.
