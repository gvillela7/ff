[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/golang-migrate/migrate/ci.yaml?branch=master)](https://github.com/golang-migrate/migrate/actions/workflows/ci.yaml?query=branch%3Amaster)
[![GoDoc](https://pkg.go.dev/badge/github.com/golang-migrate/migrate)](https://pkg.go.dev/github.com/golang-migrate/migrate/v4)

# Desafio
__Desafio Frete Fácil__

## Importante
* As portas 3306 (MySQL), 6379 (Redis) e 8000 (app) devem estar livres na sua máquina.
* Clone do repositório: ```git clone```

```bash
$ cd ff # entrar na pasta do projeto
$ make docker-run
```

### Migrations

```bash
$ make migrate-run
```

## Consuminado a API

* URL da API: http://localhost:8000
* Endpoint 1: http://localhost:8000/api/v1/quote
* Endpoint 2: http://localhost:8000/api/v1/metrics?last_quotes=2025-08-05

