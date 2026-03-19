# use a Debian-based image so Playwright browsers can run
FROM node:22-bullseye

WORKDIR /app

# install OS packages that Playwright's browsers need
RUN apt-get update && apt-get install -y \
    libnss3 libxss1 libasound2 libatk1.0-0 libcups2 \
    libx11-xcb1 libxcomposite1 libxdamage1 libxrandr2 \
    libgbm1 libgtk-3-0 libatspi2.0-0 libnspr4 \
  && rm -rf /var/lib/apt/lists/*

# Install dependencies early
COPY package*.json ./
RUN npm install && \
    npx playwright install && \
    npx playwright install-deps || true

# copy the rest of the sources (mounted during development)
COPY . .

EXPOSE 5173

# Start vite development server on all interfaces so host can reach it
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0", "--port", "5173"]
