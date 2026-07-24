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
