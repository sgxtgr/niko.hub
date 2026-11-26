defmodule ChatOrchestrator.MixProject do
  use Mix.Project

  def project do
    [
      app: :chat_orchestrator,
      version: "0.1.0",
      elixir: "~> 1.18",
      deps: [
        {:bandit, "~> 1.15.0"},
        {:websock_adapter, "~> 0.5.8"}
      ]
    ]
  end

  def application do
    [
      extra_applications: [:logger],
      mod: {ChatOrchestrator.Application, []},
      env: [dev_ws: Mix.env() == :dev, port: if(Mix.env() == :test, do: 0, else: 4001)]
    ]
  end
end
