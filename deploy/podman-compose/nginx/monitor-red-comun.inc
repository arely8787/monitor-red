# Ajustes comunes de los tres server HTTPS (los incluye monitor-red.conf).
http2 on;
ssl_certificate     /etc/nginx/certs/monitor-red.crt;
ssl_certificate_key /etc/nginx/certs/monitor-red.key;
ssl_protocols       TLSv1.2 TLSv1.3;

client_max_body_size 2m;

add_header X-Servido-Por $instancia always;
add_header X-Dominio $dominio always;

# Si una app no contesta en 1 s, Nginx pasa la petición a la otra y la deja
# fuera 10 s (max_fails=1 fail_timeout=10s en monitor-red.conf). Dentro de la
# red interna una app sana contesta en milisegundos.
proxy_connect_timeout 1s;

location = /api/auth/login {
    limit_req zone=login burst=5 nodelay;
    limit_req_status 429;
    proxy_pass http://monitor_red;
    proxy_set_header Host $host;
    proxy_set_header Origin $origen;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
}

location / {
    proxy_pass http://monitor_red;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header Origin $origen;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_read_timeout 60s;
}
