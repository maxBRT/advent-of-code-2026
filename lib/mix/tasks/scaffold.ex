defmodule Mix.Tasks.Scaffold do
  use Mix.Task

  @impl Mix.Task
  def run(args) do
    {opts, _rest, _invalid} = OptionParser.parse(args, strict: [day: :integer])
    day = Keyword.get(opts, :day)
    IO.puts(day)
  end
end
