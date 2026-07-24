# Release Notes — v0.8.0

## listunsub-cli — Captura de message ID por sender

### Rastreamento de mensagens
- **message_ids no JSON** — cada sender no output do `list` agora inclui o array `message_ids` com o ID de cada mensagem do Gmail encontrada.
- **Field mask corrigido** — chamada à API do Gmail passou a solicitar o campo `id`, que antes era omitido e deixava os IDs vazios.

### Correções
- **clean.go, clean_test.go, usecases/clean.go** — arquivos do comando `clean` (documentado desde v0.7.0) nunca tinham sido versionados; um clone novo do repositório não compilava.
- **.gitignore** — padrão `listunsub-cli` sem âncora casava também com o diretório `cmd/listunsub-cli`, bloqueando `git add` de qualquer arquivo dentro dele.
- **Higiene do repositório** — `AGENTS.md`, `.claude/` e `.compozy/` (arquivos internos de tooling) removidos do histórico do git e adicionados ao `.gitignore`; diretório `output/` (dados de scan com endereços reais) também passou a ser ignorado.

### Testes
- **152 testes** passando em 7 pacotes.

---

# Release Notes — v0.7.1

## listunsub-cli — Retry logic for API rate limits

### Resiliência
- **Retry automático** — quando a API do Gmail retorna `429` ou `403 (Quota exceeded)`, o comando aguarda e tenta novamente.
- **Backoff exponencial** — espera 2s, 4s, 8s entre tentativas (máx 3 retries).
- **Verbose logging** — mostra aviso `⚠ rate limit exceeded, waiting 2s...` quando ativo.
- **Aplicação global** — retry implementado para `List`, `Get` e `Trash` operations.

### Testes
- **149 testes** passando em 7 pacotes.

---

# Release Notes — v0.7.0

## listunsub-cli — Clean command + email deletion

### Clean Command
- **listunsub-cli clean --from-latest-run** — move all emails from scanned senders to trash
- **listunsub-cli clean --from-json \<file\>** — clean emails from a specific JSON file
- **listunsub-cli clean --from-latest-run --execute --yes** — clean without confirmation
- **Dry-run por padrão** — mostra quantos e-mails seriam movidos para a lixeira
- **Rate limiting** — same semaphore + delay pattern as unsubscribe
- **Batch output** — progresso `[N/total] sender ✓ X/Y trashed` + resumo final

### Gmail API
- **GmailModifyScope** — novo escopo OAuth necessário para modificar mensagens (mover para lixeira)
- **FetchMessageIDs** — novo método para buscar IDs de mensagens por query
- **TrashMessages** — novo método para mover mensagens para a lixeira
- Usuários existentes precisam re-autorizar: `listunsub-cli setup --email <email>`

### Testes
- **149 testes** passando em 7 pacotes
- Novos testes para `CleanUseCase`, `clean` command flags, `FetchMessageIDs`

---

# Release Notes — v0.6.0

## listunsub-cli — Batch unsubscribe + rate limiting

### Batch Unsubscribe
- **listunsub-cli unsubscribe --from-json \<file\>** — lê senders de um arquivo JSON gerado pelo `list`
- **listunsub-cli unsubscribe --from-latest-run** — lê todos os senders do último scan
- **listunsub-cli unsubscribe --from-latest-run --execute --yes** — executa tudo sem confirmação
- **Sem re-fetch do Gmail API** — usa dados já salvos nos JSONs, evitando estourar quota
- Mensagens de erro amigáveis quando JSONs não existem (sugere rodar `list` primeiro)

### Rate Limiting
- **Semáforo** — max 5 goroutines concorrentes para HTTP POST
- **Delay** — 200ms entre cada unsubscribe (evita estourar quota do serviço destino)
- **Backoff exponencial** — 429 → espera 2s, 4s, 8s (max 3 retries)

### Verificação de Resposta
- **Status code** — 2xx = sucesso, 4xx/5xx = falha
- **Body keywords** — detecta "error", "invalid", "not found" no corpo da resposta
- **Output em batch** — progresso `[N/total] sender ✓/✗` + resumo final

### Testes
- **147 testes** passando em 7 pacotes
- Novos testes para `truncateSender`, `determineMethod`, flags batch

---

# Release Notes — v0.5.0

## listunsub-cli — Varredura incremental + paginação + auto-resume

### Salvamento Incremental
- **Diretório por execução** — `output/run-YYYYMMDD-HHMMSS/` com `page-001.json`, `page-002.json`, etc.
- **Manifest atômico** — `manifest.json` com metadados (hora início, última página, total senders, pageToken)
- **Deduplicação** — cada page-NNN.json contém apenas senders novos descobertos naquela página
- **Zero perda de dados** — se o processo morrer, progresso já está salvo

### Paginação Explícita
- **listunsub-cli list --start-page N --stop-page M** — controla onde começar e parar
- **Validação** — erro claro se `stop-page < start-page`

### Auto-Resume
- **Detecção automática** — sem flags, encontra último run directory e continua de onde parou
- **Janela de 24h** — só retoma execuções recentes (evita tokens expirados)
- **Fallback** — se token expirou, volta para page-number skipping com aviso

### Performance
- **Fetch concorrente** — goroutines com WaitGroup (HTTP/2 multiplexa automaticamente)
- **Search query** — `--query "has:unsubscribe"` para pré-filtrar mensagens
- **--scan-all** — bypass do filtro para varredura completa

### Novas Flags
- `--start-page`, `--stop-page` — controle de paginação
- `--output-dir` / `-d` — diretório de saída (default `./output/`)
- `--query` / `-q` — consulta de busca (default `has:unsubscribe`)
- `--scan-all` — ignora filtro, varre tudo

### Breaking Change
- **Escopo OAuth** — mudou de `GmailMetadataScope` para `GmailReadonlyScope` (necessário para busca com `q`)
- Usuários existentes precisam re-autorizar: `listunsub-cli setup --email <email>`

### Testes
- **138 testes** passando em 7 pacotes
- Novos testes para `FetchOptions`, `findLatestRun`, `maybeResume`, flags CLI

---

# Release Notes — v0.4.0

## listunsub-cli — UseCase pattern + comando unsubscribe

### Arquitetura
- **UseCase pattern** introduzido em `cmd/listunsub-cli/usecases/`
  - `ListUseCase` — orquestra fetch, parse, grouping por sender
  - `SetupUseCase` — orquestra OAuth, teste conexão, keychain, config
  - `UnsubscribeUseCase` — orquestra fetch, parse, confirmação, execução HTTP/mailto
- **Prompter interface** — padrão para confirmações interativas (y/n)
- Comandos `setup`, `list`, `unsubscribe` refatorados para usar UseCases
- `config` permanece como está (simples o suficiente)

### Novo Comando: `unsubscribe`
- **listunsub-cli unsubscribe \<sender\>** — descadastra de um remetente específico
- **Dry-run por padrão** — mostra o que seria enviado sem executar
- **--execute** — executa o unsubscribe real (HTTP POST one-click RFC 8058 ou mailto)
- **--method** — força método específico (`auto`, `http`, `mailto`)
- Confirmação interativa "y/n" antes de executar
- HTTP POST inclui header `List-Unsubscribe: One-Click` conforme RFC 8058
- Fallback automático pra mailto se HTTP falhar

### OAuth
- **gmail.send scope** adicionado ao setup — permite envio de e-mails via Gmail API
- Usuários existentes precisam re-autorizar pra ganhar permissão de envio

### Testes
- **129 testes** passando em 7 pacotes
- **88.5% cobertura** no pacote usecases
- httptest server valida comportamento HTTP POST
- Mocks para MailSource, Prompter, HTTP Client

---

# Release Notes — v0.3.0

## listunsub-cli — Progresso de scan + export JSON

### CLI
- **list**: nova flag `-v/--verbose` — mostra progresso do scan (página e mensagens processadas) pra deixar claro que o comando não travou em inboxes grandes
- **list**: nova flag `-o/--output` — salva o resultado (sender, contagem de mensagens, suporte a one-click, links mailto/http) em JSON no caminho informado

### Docs
- README atualizado com exemplos das novas flags `-v` e `-o`

---

# Release Notes — v0.2.0

## listunsub-cli — Setup interativo + docs de OAuth

### CLI
- **setup** agora pede Client ID/Secret do Google interativamente via stdin quando `LISTUNSUB_GMAIL_CLIENT_ID`/`LISTUNSUB_GMAIL_CLIENT_SECRET` não estão setados — não precisa mais configurar env var antes de rodar `listunsub-cli setup`
- 32 testes passando

### Docs
- Guia de credenciais OAuth documenta modo **Testing** do Google: como adicionar usuário de teste (Público-alvo → Usuários de teste) pra evitar `Erro 403: access_denied`

---

# Release Notes — v0.1.0

## listunsub — Toolkit de Higiene de Descadastro de E-mail

Primeiro release público. Lib Go standalone + CLI pra escanear inbox Gmail e listar remetentes com suporte a unsubscribe.

## Features

### Lib (`github.com/dinaerteneto/listunsub`)
- **Parse()** — extrai mailto URI e HTTPS URL de header `List-Unsubscribe` (RFC 2369)
- **ParseOneClickPost()** — detecta suporte a one-click unsubscribe (RFC 8058)
- **Zero dependências externas** — parsing puro de string
- **Testes robustos** — 28 testes table-driven com fixtures de substack, mailchimp, sendgrid
- **92.9% coverage**

### CLI (`listunsub-cli`)
- **setup** — wizard interativo com OAuth Gmail, teste de conexão, storage seguro em keychain
- **list** — tabela de remetentes com contagem de mensagens e suporte a one-click
- **config list/remove** — gestão de contas conectadas
- **Adapter pattern** — arquitetura pronta pra Outlook/IMAP na Fase 2

### Segurança
- OAuth2 (nunca vê senha do usuário)
- Token guardado no OS keychain (macOS Keychain, Windows Credential Manager, Linux Secret Service)
- Sem fallback pra texto puro em disco
- Sem backend, sem banco de dados, sem coleta de dado

## Instalação

```bash
# Lib
go get github.com/dinaerteneto/listunsub

# CLI
go install github.com/dinaerteneto/listunsub/cmd/listunsub-cli@latest
```

## Estatísticas
- **107 testes** passando
- **6 pacotes** Go
- **26 arquivos** de código
- **0 dependências** na lib pública
- **MIT License**

## Roadmap
- **Fase 2**: Suporte IMAP (Outlook, Hotmail, Yahoo)
- **Fase 3**: Execução real de unsubscribe + SaaS privado
