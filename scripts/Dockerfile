FROM alpine:3.25

RUN apk add --no-cache bash curl

COPY seed.sh /seed.sh

ENTRYPOINT ["bash", "/seed.sh"]