defmodule ChatOrchestrator.Tickets do
  use GenServer

  def start_link(_), do: GenServer.start_link(__MODULE__, %{}, name: __MODULE__)
  def issue(token), do: GenServer.call(__MODULE__, {:issue, token})
  def consume(ticket), do: GenServer.call(__MODULE__, {:consume, ticket})

  @impl true
  def init(state), do: {:ok, state}

  @impl true
  def handle_call({:issue, _token}, _from, state) when map_size(state) >= 4096,
    do: {:reply, {:error, :capacity}, state}

  def handle_call({:issue, token}, _from, state) do
    <<a::48, _::4, b::12, _::2, c::62>> = :crypto.strong_rand_bytes(16)
    ticket = Base.encode16(<<a::48, 4::4, b::12, 2::2, c::62>>, case: :lower)
    <<p1::binary-size(8), p2::binary-size(4), p3::binary-size(4), p4::binary-size(4), p5::binary>> = ticket
    ticket = Enum.join([p1, p2, p3, p4, p5], "-")
    expires = System.monotonic_time(:millisecond) + 60_000
    Process.send_after(self(), {:expire, ticket}, 60_000)
    expires_at = DateTime.utc_now() |> DateTime.add(60, :second) |> DateTime.to_iso8601()
    {:reply, {:ok, ticket, expires_at}, Map.put(state, ticket, {token, expires})}
  end

  def handle_call({:consume, ticket}, _from, state) do
    {entry, state} = Map.pop(state, ticket)
    now = System.monotonic_time(:millisecond)
    reply = case entry do
      {token, expires} when expires > now -> {:ok, token}
      _ -> :error
    end
    {:reply, reply, state}
  end

  @impl true
  def handle_info({:expire, ticket}, state), do: {:noreply, Map.delete(state, ticket)}

  @impl true
  def format_status(status), do: Map.put(status, :state, :redacted)
end
