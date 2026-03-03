# ===== BUILD STAGE =====
FROM node:22-alpine AS builder

WORKDIR /app

# Instalacija dependencija
COPY package*.json ./
RUN npm ci

# Kopiraj ceo frontend
COPY . .

# Build produkcione fajlove
RUN npm run build

# ===== RUNTIME STAGE - Development =====
FROM node:22-alpine

WORKDIR /app

# Instalacija dependencija za dev
COPY package*.json ./
RUN npm ci

# Kopiraj ostatak koda
COPY . .

# Kopiraj build iz builder stage-a
COPY --from=builder /app/dist /app/dist

EXPOSE 5173

# Vite mora da sluša na 0.0.0.0 u dockeru
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0", "--port", "5173"]
