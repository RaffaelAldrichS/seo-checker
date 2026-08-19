# --- Build ---
FROM node:22-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# --- Serve ---
FROM nginx:alpine
# Rendered to /etc/nginx/conf.d/default.conf at container start by the official
# image's 20-envsubst-on-templates.sh (substitutes ${API_TOKEN}, keeps $host &
# friends untouched). Do NOT copy into conf.d directly — nginx stock images do
# not substitute env vars in plain conf files.
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /app/dist /usr/share/nginx/html

# Optional basic-auth gate at the reverse proxy (public self-hosted deploy).
# When BASIC_AUTH_PASSWORD is empty, no auth is configured. The generated
# snippet is included unconditionally from nginx.conf so the file must exist.
ARG BASIC_AUTH_USER
ARG BASIC_AUTH_PASSWORD
RUN if [ -n "$BASIC_AUTH_PASSWORD" ]; then \
      apk add --no-cache apache2-utils && \
      htpasswd -bc /etc/nginx/.htpasswd "${BASIC_AUTH_USER:-admin}" "${BASIC_AUTH_PASSWORD}" && \
      printf 'auth_basic "SEO Checker";\nauth_basic_user_file /etc/nginx/.htpasswd;\n' > /etc/nginx/auth_snippet.conf; \
    else \
      printf '# basic auth disabled\n' > /etc/nginx/auth_snippet.conf; \
    fi

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]