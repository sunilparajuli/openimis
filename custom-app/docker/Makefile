COMPOSE := docker compose

.PHONY: up down build rebuild logs ps psql shell-api clean

up:        ## Start the full stack in the background
	$(COMPOSE) up -d --build

down:      ## Stop containers (keep DB data)
	$(COMPOSE) down

build:     ## Build images without starting
	$(COMPOSE) build

rebuild:   ## Force a clean rebuild
	$(COMPOSE) build --no-cache

logs:      ## Tail logs for all services
	$(COMPOSE) logs -f --tail=200

ps:        ## Show container status
	$(COMPOSE) ps

psql:      ## Open a psql shell in the postgres container
	$(COMPOSE) exec postgres psql -U $${POSTGRES_USER:-IMISuser} -d $${POSTGRES_DB:-IMIS}

shell-api: ## Shell into the api container
	$(COMPOSE) exec api sh

clean:     ## Stop AND drop the postgres volume (DESTROYS DATA)
	$(COMPOSE) down -v
