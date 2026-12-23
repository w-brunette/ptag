# Autorização permanente para o PostgreSQL local em Docker

O usuário autoriza a execução dos comandos necessários às tarefas do PTAG no PostgreSQL local em Docker, sem pedir nova confirmação a cada operação. A autorização vale também para sessões futuras e inclui consultas, manutenção, migrações, backups, restaurações, limpeza de dados e recriação da base local.

## Escopo

Antes de alterar dados, confira se a conexão aponta para o PostgreSQL local em Docker e se o alvo pertence ao PTAG. A configuração de desenvolvimento usa o banco `ptag` em `127.0.0.1:5432`. O nome do contêiner pode variar. A autorização também cobre os esquemas isolados criados pelos testes do projeto.

Execute operações destrutivas apenas quando fizerem parte da tarefa solicitada. Preserve os demais bancos, esquemas e volumes compartilhados. A autorização não abrange produção, ambientes remotos ou dados de outros projetos.

Se o ambiente de execução exigir aprovação técnica, use o mecanismo de aprovação disponível. A autorização do projeto permanece válida.

Siga a [especificação de validação](validacao.md) e informe brevemente o resultado das operações locais.
