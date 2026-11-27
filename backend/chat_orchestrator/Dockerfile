FROM elixir:1.18.4-otp-27 AS build
WORKDIR /app
ENV MIX_ENV=prod
RUN mix local.hex --force && mix local.rebar --force
COPY mix.exs mix.lock ./
RUN mix deps.get --only prod && mix deps.compile
COPY lib ./lib
RUN mix release

FROM elixir:1.18.4-otp-27
WORKDIR /app
COPY --from=build /app/_build/prod/rel/chat_orchestrator ./
ENV CHAT_BIND_IP=0.0.0.0 CHAT_PORT=4000
USER 65534:65534
EXPOSE 4000
CMD ["/app/bin/chat_orchestrator", "start"]
