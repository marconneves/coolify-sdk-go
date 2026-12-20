# Coolify SDK for Go

SDK em Go para a API do [Coolify](https://coolify.io/) v4 (`/api/v1`). Usado pelo
[Terraform Provider Coolify](https://github.com/marconneves/terraform-provider-coolify).

Cobre **todas as 334 operações** do OpenAPI oficial do Coolify **v4.7.13**
(`internal/codegen/openapi.json`). O teste `tests/coverage_test.go` falha se alguma
operação do documento ficar sem método.

- Documentação da API: <https://coolify.io/docs/api-reference>
- OpenAPI: <https://github.com/coollabsio/coolify/blob/v4.x/openapi.json>

## Instalação

```bash
go get github.com/marconneves/coolify-sdk-go
```

## Uso

```go
package main

import (
	"context"
	"fmt"

	coolify "github.com/marconneves/coolify-sdk-go"
	"github.com/marconneves/coolify-sdk-go/application"
	"github.com/marconneves/coolify-sdk-go/client"
)

func main() {
	ctx := context.Background()
	sdk := coolify.Init("https://coolify.example.com", "seu-token")

	apps, err := sdk.Application.List(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println(len(*apps), "aplicações")

	tag := "v2"
	err = sdk.Application.Update(ctx, "app-uuid", &application.UpdateApplicationDTO{DockerRegistryImageTag: &tag})
	if client.IsNotFound(err) {
		fmt.Println("aplicação não existe")
	} else if err != nil {
		fmt.Println(err) // coolify: PATCH /api/v1/applications/app-uuid returned 422 Unprocessable Entity: {"message":...}
	}
}
```

Para timeouts, proxies ou transportes próprios use `coolify.InitWithHTTPClient(host, token, httpClient)`.

### Grupos da API

| Campo do `Sdk`   | Pacote          | Cobre |
|------------------|-----------------|-------|
| `Application`    | `application`   | aplicações (criação por repo público/privado, GitHub/Gitea App, deploy key, Dockerfile, imagem), logs, envs, storages e backups de volume, tags, previews, scheduled tasks, DNS, rollback, clone, move/migrate, vulnerabilidades |
| `Database`       | `database`      | bancos (PostgreSQL, MySQL, MariaDB, Redis, KeyDB, Dragonfly, ClickHouse, MongoDB, SQLite), backups, imports, envs, storages, tags, logs |
| `Service`        | `service`       | services, suas aplicações e bancos, envs, storages, tags, scheduled tasks, DNS |
| `Server`         | `server`        | servidores, proxy, sentinel, log drains, docker cleanup, registries, cloudflare tunnel, envs compartilhadas, transferência entre instâncias |
| `Project`        | raiz            | projetos, ambientes, envs compartilhadas de projeto e ambiente |
| `Team`           | raiz            | times, membros, time do token, envs compartilhadas do time |
| `PrivateKey`     | raiz            | chaves SSH |
| `Api`            | raiz            | versão, desativar API, MCP, settings de e-mail, audit events, recursos, vulnerabilidades, zonas DNS |
| `Deployment`     | `deployment`    | listar, consultar, disparar (`/deploy`) e cancelar deployments |
| `Destination`    | `destination`   | destinations (redes docker) |
| `Tag`            | `tag`           | tags |
| `S3Storage`      | `s3storage`     | storages S3 |
| `GitApp`         | `gitapp`        | GitHub, GitLab e Gitea apps |
| `Notification`   | `notification`  | canais de notificação do time |
| `Security`       | `security`      | integration tokens e secret managers |
| `CloudProvider`  | `cloudprovider` | tokens de cloud, cloud-init, Hetzner, DigitalOcean, Vultr, Hostinger |

Os schemas do OpenAPI ficam em `models`.

### Erros

Toda resposta fora de 2xx vira um `*client.APIError` com `StatusCode`, `Method`,
`Path`, o corpo cru (`Body`) e, quando o corpo é JSON, `Message`, `Detail` (`error`) e
`Errors` (erros de validação por campo). Use `errors.As` ou os atalhos
`client.IsNotFound(err)`, `client.IsUnauthorized(err)` e `client.StatusCode(err)`.

O Coolify responde **400** tanto para token inválido quanto para corpo vazio ou inválido
(`"Empty JSON."`). Por isso os métodos `Update` não enviam nada quando o DTO não tem
nenhum campo preenchido.

## Desenvolvimento

O código `zz_generated*.go` e `models/` é gerado a partir do OpenAPI:

```bash
go generate ./...   # python3 internal/codegen/gen.py && gofmt -w .
go test ./...
```

- `internal/codegen/openapi.json`: OpenAPI fixado (atualize para mudar de versão do Coolify).
- `internal/codegen/routes.txt`: operationId → pacote, receiver e nome do método. Operações
  marcadas `hand` são implementadas à mão (API histórica do SDK).
- `internal/codegen/dtos.txt` e `legacy_fields.json`: DTOs históricos regenerados a partir do
  spec, mantendo nome e tipo dos campos que já existiam (compatibilidade).
- Cada método gerado tem um teste `httptest` que confere verbo, rota, query, corpo JSON e a
  decodificação de um payload no formato do spec.

Testes contra uma instância real (somente leitura):

```bash
COOLIFY_HOST=https://coolify.example.com COOLIFY_TOKEN=... go test -tags integration ./tests/
```

## Licença

[MIT](LICENSE)
