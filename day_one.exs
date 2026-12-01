defmodule DayOne do
  def part_one(input) do
    ids = String.split(input, "\n") |> List.delete("")

    fq = ids 
    |> Enum.frequencies() 
    |> Map.to_list 
    |> Enum.sort_by(fn {_k, v} -> v end, :desc)

    fq 
    |> Enum.take(3) 
    |> Enum.map(fn {id, _v} -> String.to_integer id end)
    |> Enum.product()
  end
  
  def part_two(input) do
    ids = String.split(input, "\n") |> List.delete("")

    fq = ids 
    |> Enum.frequencies() 
    |> Map.to_list 
    |> Enum.sort_by(fn {_k, v} -> v end)

    fq 
    |> Enum.take(3) 
    |> Enum.map(fn {id, _v} -> String.to_integer id end)
    |> Enum.product()
  end
end

