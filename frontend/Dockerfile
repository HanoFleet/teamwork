FROM node:22-alpine@sha256:ceef4ecff79880c75b64a972db74a4ce8f5a5d8880459db14b03e9aa8be7cf31 AS build
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci --include=optional
COPY . .
RUN npm run build

FROM nginx:1.27-alpine@sha256:1c7709d5f4d86d38773f8f908825dbc968da1fe2ee9d1d2542eeeb504a6a4fa8
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/dist /usr/share/nginx/html
