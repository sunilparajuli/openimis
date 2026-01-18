#!/bin/bash

# --- Configuration ---
OPENIMIS_FE_JS_REPO="https://github.com/openimis/openimis-fe_js.git"
OPENIMIS_FE_INSUREE_JS_REPO="https://github.com/openimis/openimis-fe-insuree_js.git"

# --- Clone Repositories into current directory ---
if [ ! -d "openimis-fe_js" ]; then
    echo "Cloning openimis-fe_js..."
    git clone "$OPENIMIS_FE_JS_REPO" openimis-fe_js
fi

if [ ! -d "openimis-fe-insuree_js" ]; then
    echo "Cloning openimis-fe-insuree_js..."
    git clone "$OPENIMIS_FE_INSUREE_JS_REPO" openimis-fe-insuree_js
fi

# --- Create Dockerfile.dev (Node 20) ---
echo "Creating Dockerfile.dev..."
cat << 'EOF' > Dockerfile.dev
FROM node:20-buster
# Install global dependencies
RUN yarn global add serve
WORKDIR /app
EXPOSE 3000
EOF

# --- Create docker-compose.yml ---
echo "Creating docker-compose.yml..."
cat << 'EOF' > docker-compose.yml
version: '3.8'
services:
  frontend:
    build:
      context: .
      dockerfile: Dockerfile.dev
    volumes:
      - ./openimis-fe_js:/app
      - ./openimis-fe-insuree_js:/modules/openimis-fe-insuree_js
      - /app/node_modules
    ports:
      - "80:3000"
    environment:
      - CHOKIDAR_USEPOLLING=true
      - WATCHPACK_POLLING=true
    entrypoint: >
      /bin/bash -c "
        cd /app &&

        echo '--- 1. Loading Configuration to update package.json ---' &&
        # This command reads openimis.json and injects the 30+ modules into package.json
        yarn load-config openimis.json &&

        echo '--- 2. Installing all modules (Core + Plugins) ---' &&
        yarn install &&

        echo '--- 3. Preparing local Insuree module ---' &&
        cd /modules/openimis-fe-insuree_js && 
        yarn install && 
        yarn link &&

        echo '--- 4. Swapping NPM version with local code ---' &&
        cd /app && 
        yarn link @openimis/fe-insuree &&

        echo '--- 5. Final Assembly Sync ---' &&
        yarn load-config openimis.json &&

        echo '--- 6. Starting Dev Server ---' &&
        yarn start
      "
EOF

echo "------------------------------------------------"
echo "Setup Complete!"
echo "Run: docker compose up --build"
echo "Access at: http://localhost:3000"