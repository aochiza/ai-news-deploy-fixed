# Используем Node.js 20 (LTS) - решает проблему со старым Node.js
FROM node:20-alpine AS build

WORKDIR /app

# Копируем package.json
COPY package*.json ./

# Устанавливаем зависимости
# --legacy-peer-deps решает проблемы с зависимостями
RUN npm install --legacy-peer-deps

# Копируем остальной код
COPY . .

# Адрес backend API, прокидывается из docker-compose build args.
# Пусто по умолчанию -> используется относительный путь '/api' (см. src/config.ts).
ARG VITE_BACKEND_URL=""
ENV VITE_BACKEND_URL=${VITE_BACKEND_URL}

# Ключ для API генерации новостей (text.pollinations.ai)
ARG VITE_POLLINATIONS_KEY=""
ENV VITE_POLLINATIONS_KEY=${VITE_POLLINATIONS_KEY}

# Сборка
RUN npm run build

# Production образ
FROM nginx:alpine
COPY --from=build /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80