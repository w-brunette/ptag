# Backup do PTAG por e-mail ou Google Drive

O timer executa o backup às 03h de Brasília e recupera uma execução perdida quando o servidor volta. O arquivo contém o banco ptag inteiro, inclusive fotos e sessões. Não inclui usuários do PostgreSQL, configurações do servidor ou segredos da aplicação. O deploy normal não instala nem altera o timer.

## Anexo por e-mail

No Mac, instale age e o cliente PostgreSQL. Gere a chave uma única vez e guarde uma cópia privada em um cofre separado. Use versões compatíveis do age no Mac e no servidor.

```bash
mkdir -p ~/.config/ptag
age-keygen -o ~/.config/ptag/backup.key
age-keygen -y ~/.config/ptag/backup.key
```

Copie somente a chave pública exibida pelo último comando para o servidor. Como root, instale age e o cliente PostgreSQL, confira /etc/ptag/db_password e prepare o remetente a partir do repositório no Linux.

```bash
install -d -m 700 /var/backups/ptag
go build -o /usr/local/bin/ptag-backup-mail ./src/cmd/ptag-backup-mail
```

Crie /etc/ptag/backup.env com permissão 600 e proprietário root. Preencha os valores abaixo com os da aplicação. O serviço é separado e precisa de credenciais AWS com ses:SendEmail, por exemplo pelo perfil da instância.

```ini
PTAG_BACKUP_MODE=email
PTAG_AGE_RECIPIENT=CHAVE_PUBLICA
ADMIN_EMAIL=administrador@example.org
SES_FROM=remetente@example.org
AWS_REGION=us-east-1
```

Siga a instalação do serviço abaixo, pulando as instruções do Drive. Confira a chegada na caixa de entrada. A aceitação pelo SES não garante entrega. O remetente limita o anexo a 28 MB e o destinatário pode ter limite menor. A cópia criptografada fica em /var/backups/ptag mesmo se o envio falhar. Ao criar uma nova cópia, o script exclui os backups desse diretório com mais de sete dias. Monitore o log e o espaço livre.

### Restaurar o anexo no Mac

Salve o anexo confiável com a extensão .dump.age. Com o PostgreSQL local iniciado e um usuário autorizado a criar bancos, ajuste o nome do arquivo e o usuário. O script lê o anexo diretamente e preserva o original. Para outra chave, defina PTAG_AGE_KEY.

```bash
export PATH="$(brew --prefix libpq)/bin:$PATH"
export PGHOST=127.0.0.1 PGPORT=5432 PGUSER=postgres
./scripts/restore.sh "$HOME/Downloads/ptag-20261227T060000Z.dump.age" ptag_recuperado
```

As mesmas regras de banco novo e verificação descritas no fim desta página se aplicam ao anexo.

## Google Drive (modo padrão sem PTAG_BACKUP_MODE)

No servidor, use uma conta administrativa. Instale o cliente PostgreSQL da mesma versão principal do servidor, Bash, coreutils, diffutils e rclone com suporte a `listremotes --long` (testado com 1.76.1). Confirme que o arquivo `/etc/ptag/db_password` contém a senha do usuário ptag.

Como root, crie uma configuração exclusiva. O rclone precisa escrever nessa pasta para atualizar o token do Google.

```sh
umask 077
install -d -m 700 /etc/ptag/backup
export RCLONE_CONFIG=/etc/ptag/backup/rclone.conf
rclone config
```

1. Crie o destino `drive` do tipo Google Drive. Autorize uma conta dedicada pelo navegador. Em servidor sem navegador, siga o comando de autorização mostrado pelo rclone em um computador de confiança. Prefira o escopo drive.file para arquivos criados pelo aplicativo.
2. Crie `ptag-backup` do tipo `crypt` sobre `drive:PTAG/backups`. Use criptografia padrão dos nomes e gere uma senha forte e uma segunda senha (salt). Deixe a configuração disponível para execução sem interação.
3. Guarde ambas as senhas e uma cópia protegida da configuração em um cofre fora do servidor e do Drive. O arquivo contém autorização e senhas reversíveis. Sem as chaves não há recuperação. Nunca envie o arquivo pelo chat ou pelo Git.
4. Confira o tipo de destino e a permissão do arquivo.

```sh
chmod 600 "$RCLONE_CONFIG"
rclone listremotes --long
```

## Instalação e verificação

Copie os três arquivos abaixo para o servidor preservando os caminhos relativos. Na pasta que contém scripts e deploy, como root, execute

```sh
install -m 750 scripts/backup.sh /usr/local/sbin/ptag-backup
install -m 644 deploy/ptag-backup.{service,timer} /etc/systemd/system/
systemctl daemon-reload
systemctl start ptag-backup.service &&
  systemctl enable --now ptag-backup.timer
journalctl -u ptag-backup.service -n 20
systemctl list-timers ptag-backup.timer
# Apenas para Google Drive
rclone --config /etc/ptag/backup/rclone.conf lsl ptag-backup:
```

No modo Drive, cada execução cria um dump temporário privado, verifica sua leitura, envia a cópia criptografada e compara os bytes após baixar e descriptografar. Reserve espaço temporário para um dump. Confira o log e monitore falhas do serviço, ausência de cópia recente e espaço disponível. Não há alerta por e-mail nem exclusão automática. Revise a retenção e a cota periodicamente. Teste a restauração antes de remover cópias antigas.

## Restauração do Drive em banco novo

Execute [scripts/restore.sh](../scripts/restore.sh) na raiz do projeto com um PostgreSQL isolado, cliente compatível com o dump e uma conta com permissão para criar bancos. Use apenas cópias confiáveis. O arquivo de configuração do rclone segue o mesmo padrão do backup. Para outro caminho, exporte RCLONE_CONFIG. Configure a autenticação do PostgreSQL pelo arquivo .pgpass ou PGPASSFILE.

```bash
export PGHOST=127.0.0.1 PGPORT=5432 PGUSER=postgres
scripts/restore.sh --list
# Substitua pelo nome exato da cópia escolhida na lista.
scripts/restore.sh ptag-20261227T030000Z.dump ptag_recuperado
```

Sem o segundo argumento, o destino é `ptag_verificacao`. O script baixa e verifica o arquivo antes de criar o banco. Se o banco já existe, a operação para sem alterar os dados. A importação usa uma transação única. Se ela falhar, o banco novo permanece para inspeção. O arquivo temporário é removido ao sair.

Confira o total de clientes exibido e os registros esperados. O usuário que restaurou é o proprietário dos objetos. As permissões originais não são importadas. Antes de usar o banco na aplicação, confira os acessos da conta ptag e a versão das migrações. O script não redireciona a aplicação. Descarte o ambiente de ensaio após a conferência, pois os dados restaurados são privados.

## Monitoramento de recursos

O serviço `ptag-resources` registra a cada cinco minutos o uso do disco do PostgreSQL, a memória disponível do servidor, a memória do serviço PTAG e o tamanho do último backup local criptografado. O aviso fica no diário do sistema e a execução termina com erro se o disco chegar a 80%, a memória disponível cair abaixo de 64 MiB ou o backup chegar a 20 MB. Não há notificação externa de alerta. Antes de atingir o limite de 28 MB por anexo, migre o destino para o Drive ou outro armazenamento adequado.

Instale como root após configurar o backup por e-mail.

```bash
install -m 755 scripts/resources.sh /usr/local/sbin/ptag-resources
install -m 644 deploy/ptag-resources.{service,timer} /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now ptag-resources.timer
systemctl start ptag-resources.service
journalctl -u ptag-resources.service -n 20
systemctl list-timers 'ptag-*'
```

Mantenha uma cópia segura da chave privada fora do servidor. Se usar um arquivo separado para as credenciais do SES em `/etc/ptag/backup.env`, atualize-o também ao trocar as credenciais da aplicação.
