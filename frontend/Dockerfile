###########################################################
#       BUILD STAGE                                       #
###########################################################
FROM node:22-alpine AS builder

WORKDIR /app

COPY package*.json ./

RUN npm ci

COPY . . 

RUN npm run build 


###########################################################
# stage 2 actual image                                    #
###########################################################


FROM nginx:alpine 

RUN rm -rf /etc/nginx/conf.d/default.conf

COPY nginx.conf.template /etc/nginx/conf.d/default.conf.template 

RUN mkdir -p /usr/share/nginx/html

COPY --from=builder /app/dist/ /usr/share/nginx/html/

COPY entrypoint.sh /entrypoint.sh

RUN chmod +x /entrypoint.sh

EXPOSE 80

CMD ["/entrypoint.sh"]
