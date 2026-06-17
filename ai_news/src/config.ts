/**
 * Адрес backend API.
 *
 * По умолчанию используется относительный путь '/api' — это работает
 * "из коробки" в production, потому что Nginx (см. nginx.conf) сам
 * проксирует /api на контейнер backend. Так фронт не зависит от того,
 * какой домен или IP в итоге будет у сервера.
 *
 * Если backend и frontend разнесены на разные домены (например,
 * api.example.com и app.example.com), задайте полный URL через
 * переменную окружения при сборке:
 *
 *   VITE_BACKEND_URL=https://api.example.com/api npm run build
 *
 * Для локальной разработки (без Docker) положите в .env.local:
 *
 *   VITE_BACKEND_URL=http://localhost:8080/api
 */
export const BACKEND_URL = import.meta.env.VITE_BACKEND_URL || '/api';
