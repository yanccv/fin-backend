# Go API Deployment

## Docker Compose Service

Add to `newfin/conf/Docker/docker-compose.yml`:

```yaml
api-go:
  build:
    context: /srv/http/gits/fin-ai/backend
    dockerfile: Dockerfile
  container_name: "newfinapi-go"
  ports:
    - 8080:8080
  environment:
    PORT: "8080"
    LOG_LEVEL: "info"
    DB_FIN_HOST: "fin-db"
    DB_FIN_PORT: "3306"
    DB_FIN_USER: "root"
    DB_FIN_PASSWORD: "kt9%W.dxdX=92^%K"
    DB_FIN_NAME: "fin"
    DB_CHAMILO_HOST: "fin-db"
    DB_CHAMILO_PORT: "3306"
    DB_CHAMILO_USER: "root"
    DB_CHAMILO_PASSWORD: "kt9%W.dxdX=92^%K"
    DB_CHAMILO_NAME: "fondoint_chamilo"
    JWT_SECRET: "keydelhash"
    CAPTCHA_SECRET: "6LdPNgwqAAAAAE-5T_cGiQ2oIJ6J404tWPh9pBXw"
    FILE_UPLOAD_PATH: "/var/www/files"
  networks:
    servicesNetwork:
  deploy:
    restart_policy:
      condition: unless-stopped
```

## Nginx Config

Update `backend.conf` to route Phase 1 endpoints to Go:

```nginx
upstream go-api {
    server api-go:8080;
}

server {
    listen        80;
    server_name backend.finplusca.local;
    access_log /var/log/nginx/access_nginx_log;
    error_log /var/log/nginx/error_backend_log;
    types_hash_bucket_size 64;
    types_hash_max_size 2048;

    root /var/www/html/backend/public;
    index index.php index.html index.htm;
    charset utf-8;
    client_max_body_size 100M;
    fastcgi_read_timeout 1800;

    # === Phase 1: Public endpoints → Go ===
    location /api/health          { proxy_pass http://go-api; }
    location /api/pais/           { proxy_pass http://go-api; }
    location /api/ciudades        { proxy_pass http://go-api; }
    location /api/aasesoria       { proxy_pass http://go-api; }
    location /api/profesiones     { proxy_pass http://go-api; }
    location /api/perfiles        { proxy_pass http://go-api; }
    location /api/pages           { proxy_pass http://go-api; }
    location /api/course/         { proxy_pass http://go-api; }
    location /api/session/publish { proxy_pass http://go-api; }
    location /api/publicity-type  { proxy_pass http://go-api; }
    location /api/publicity-price { proxy_pass http://go-api; }
    location /api/publicity-seccion { proxy_pass http://go-api; }
    location /api/contact         { proxy_pass http://go-api; }
    location /api/suscripciones   { proxy_pass http://go-api; }
    location /api/agendas/        { proxy_pass http://go-api; }
    location /api/usuarios/login  { proxy_pass http://go-api; }
    location /api/usuarios/add    { proxy_pass http://go-api; }
    location /api/usuarios/perfilProfesional { proxy_pass http://go-api; }

    # === Remaining routes → PHP (fallback) ===
    location / {
        if (-f $request_filename) { break; }
        if (!-e $request_filename) {
            rewrite ^(.+)$ /index.php?_url=$1 last;
            break;
        }
    }

    error_page 404 /404.html;
    error_page 500 502 503 504 /50x.html;
    location = /50x.html {
        root /usr/share/nginx/html;
    }

    location ~ [^/]\.php(/|$) {
        try_files $uri =404;
        fastcgi_split_path_info ^(.+?\.php)(/.*)$;
        fastcgi_pass api-php:9000;
        fastcgi_index /index.php;
        fastcgi_param PATH_INFO       $fastcgi_path_info;
        fastcgi_param SCRIPT_FILENAME $document_root$fastcgi_script_name;
        include /etc/nginx/fastcgi_params;
        fastcgi_read_timeout 300000;
    }
}
```
