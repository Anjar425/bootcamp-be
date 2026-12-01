FROM php:8.2-cli

RUN apt-get update && apt-get install -y --no-install-recommends \
    git unzip libpq-dev \
    && docker-php-ext-install pdo pdo_pgsql \
    && rm -rf /var/lib/apt/lists/*

COPY --from=composer:2 /usr/bin/composer /usr/bin/composer

WORKDIR /var/www/html

RUN composer config --global policy.advisories.block false \
    && composer create-project --no-interaction --prefer-dist laravel/laravel:^8.0 . \
    && cp .env.example .env \
    && php artisan key:generate

COPY config/database.php config/database.php
COPY routes/api.php routes/api.php
COPY routes/web.php routes/web.php
COPY app/ app/
COPY resources/views/ resources/views/

# artisan serve tanpa --no-reload menghapus semua env container (kecuali
# APP_ENV, PHP_CLI_SERVER_WORKERS, dll.) bila ada .env, sehingga DB_* dari
# docker-compose tidak terbaca dan Laravel jatuh ke .env skeleton (mysql).
# Beberapa worker agar request paralel tidak antre satu per satu.
ENV PHP_CLI_SERVER_WORKERS=4

EXPOSE 8000
CMD ["php", "artisan", "serve", "--host=0.0.0.0", "--port=8000", "--no-reload"]
