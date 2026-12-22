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

## Sequência segura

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
- Não foi confirmado se o backup pode ser transformado em serviço PostgreSQL ou exportado gratuitamente após o prazo.
- A operação oficial para criar uma cópia de um backup é **Fork service**. Ela exige escolher o backup ou ponto no tempo, o nome, a nuvem e o plano do novo serviço.
- `Fork service` não substitui uma exportação local e não foi confirmado como gratuito ou como disponível para recuperação após a desativação do Free.
- Não foi iniciado e confirmado um método de restauração ou exportação desses snapshots.
- Não executar `pgloader`, alterar credenciais do Render ou remover o MySQL antes de haver uma cópia restaurável dos dados e uma validação completa.

Neste estado, o bloqueio principal não é técnico no backend — a preparação PostgreSQL já está mergeada — mas a obtenção gratuita e verificável dos dados do MySQL antigo.

## Estado após o prazo oficial

A documentação oficial da Aiven afirma que, em 21/12/2026, os serviços MySQL Free restantes são desligados e seus dados e backups são excluídos. Depois da retirada dos serviços, não há um fluxo confirmado de recuperação automática de dados pelo plano gratuito.

Os snapshots visíveis antes do prazo não comprovam que os dados continuarão disponíveis ou que podem ser exportados sem restaurar um serviço pago. Não tentar transformar a existência de backups em uma garantia de recuperação.

Como o usuário não deseja pagar, não há uma próxima ação do backend que possa recuperar os dados sem uma fonte externa do MySQL. Opções válidas são:

1. verificar se o usuário possui outro dump, backup local ou cópia do banco;
2. aceitar migrar somente o esquema e criar dados novos no PostgreSQL;
3. revisar uma opção paga, apenas se o usuário alterar explicitamente a decisão de não pagar.
