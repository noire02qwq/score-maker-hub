FROM node:22-alpine AS builder
ARG PNPM_REGISTRY=https://registry.npmmirror.com

WORKDIR /app
RUN npm install -g pnpm@10.34.10 --registry="${PNPM_REGISTRY}" --no-audit --no-fund
COPY package.json pnpm-lock.yaml* .npmrc* ./
RUN pnpm config set registry "${PNPM_REGISTRY}" \
    && pnpm install --frozen-lockfile
COPY . .
RUN pnpm run build

FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/dist /usr/share/nginx/html
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
