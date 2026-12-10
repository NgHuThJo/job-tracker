# Base image
FROM node:26-slim AS base
# Every new FROM instruction resets working directory
# to new FROM block's base image default (usually "/")
WORKDIR /frontend
COPY /frontend/package*.json .

# Development image
FROM base AS dev
# WORKDIR is inherited from base, only completely newly
# introduced "FROM <some new image>" reset it
RUN npm ci
COPY /frontend ./
EXPOSE 5173
# Note: no ENTRYPOINT means container treats first item in
# both shell form and exec form as command
# Shell form runs command inside shell; shell will be PID 1
# This is exec form; it runs command directly as PID 1
# Prefer exec form for proper signal propagation
CMD [ "npm", "run", "dev" ]

# Production build state
FROM base AS build
RUN npm ci
COPY /frontend ./
RUN npm run build

# Production runtime
FROM nginx:alpine AS prod
COPY --from=build /frontend/dist /usr/share/nginx/html
EXPOSE 80
# Containers run as long as its main process (PID 1) runs,
# running Nginx as background process would end main process
# immediately and container would shut down
CMD [ "nginx", "-g", "daemon off;" ]

# Runtime
# FROM nginx:alpine
# COPY nginx/default.conf /etc/nginx/conf.d/default.conf
# COPY --from=build /frontend/dist /usr/share/nginx/html