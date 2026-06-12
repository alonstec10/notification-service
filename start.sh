export SMTP_HOST=localhost
export SMTP_PORT=1025
export SMTP_USERNAME=
export SMTP_PASSWORD=
export SMTP_FROM=alonstec10@gmail.com


docker run -d -p 1025:1025 -p 8025:8025 axllent/mailpit
