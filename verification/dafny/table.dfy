module PlutoTable {
  datatype Cell = Cell(row: int, column: int, value: int)
  datatype State = State(rows: seq<int>, columns: seq<int>, cells: seq<Cell>, fixed: bool)
  datatype Change = Change(state: State, ok: bool)

  function HasCoord(cells: seq<Cell>, row: int, column: int): bool
    decreases cells
  {
    cells != [] && ((cells[0].row == row && cells[0].column == column) || HasCoord(cells[1..], row, column))
  }

  predicate UniqueCells(cells: seq<Cell>)
    decreases cells
  {
    cells == [] || (!HasCoord(cells[1..], cells[0].row, cells[0].column) && UniqueCells(cells[1..]))
  }

  predicate Valid(s: State) {
    UniqueCells(s.cells) &&
    (!s.fixed || forall i :: 0 <= i < |s.cells| ==>
      s.cells[i].row in s.rows && s.cells[i].column in s.columns)
  }

  function DeleteCoord(cells: seq<Cell>, row: int, column: int): seq<Cell>
    requires UniqueCells(cells)
    ensures |DeleteCoord(cells, row, column)| <= |cells|
    ensures !HasCoord(DeleteCoord(cells, row, column), row, column)
    ensures forall r, c :: HasCoord(DeleteCoord(cells, row, column), r, c) ==> HasCoord(cells, r, c)
    decreases cells
  {
    if cells == [] then [] else if cells[0].row == row && cells[0].column == column then cells[1..]
    else [cells[0]] + DeleteCoord(cells[1..], row, column)
  }

  lemma DeleteUnique(cells: seq<Cell>, row: int, column: int)
    requires UniqueCells(cells)
    ensures UniqueCells(DeleteCoord(cells, row, column))
    decreases cells
  {
    if cells != [] && (cells[0].row != row || cells[0].column != column) {
      DeleteUnique(cells[1..], row, column);
      assert !HasCoord(DeleteCoord(cells[1..], row, column), cells[0].row, cells[0].column);
      assert UniqueCells([cells[0]] + DeleteCoord(cells[1..], row, column));
    }
  }

  lemma HasCoordAt(cells: seq<Cell>, i: nat)
    requires i < |cells|
    ensures HasCoord(cells, cells[i].row, cells[i].column)
    decreases i
  {
    if i > 0 {
      HasCoordAt(cells[1..], i - 1);
    }
  }

  lemma DeleteFixedMembers(rows: seq<int>, columns: seq<int>, cells: seq<Cell>, row: int, column: int)
    requires UniqueCells(cells)
    requires forall i :: 0 <= i < |cells| ==> cells[i].row in rows && cells[i].column in columns
    ensures forall i :: 0 <= i < |DeleteCoord(cells, row, column)| ==>
      DeleteCoord(cells, row, column)[i].row in rows && DeleteCoord(cells, row, column)[i].column in columns
    decreases cells
  {
    if cells != [] {
      DeleteFixedMembers(rows, columns, cells[1..], row, column);
      if cells[0].row != row || cells[0].column != column {
        forall i | 0 <= i < |DeleteCoord(cells, row, column)|
          ensures DeleteCoord(cells, row, column)[i].row in rows && DeleteCoord(cells, row, column)[i].column in columns
        {
          if i > 0 {
            assert DeleteCoord(cells, row, column)[i] == DeleteCoord(cells[1..], row, column)[i-1];
          }
        }
      }
    }
  }

  lemma DeleteValid(s: State, row: int, column: int)
    requires Valid(s)
    ensures Valid(State(s.rows, s.columns, DeleteCoord(s.cells, row, column), s.fixed))
  {
    DeleteUnique(s.cells, row, column);
    if s.fixed {
      DeleteFixedMembers(s.rows, s.columns, s.cells, row, column);
    }
  }

  lemma HasCoordAppend(cells: seq<Cell>, cell: Cell, row: int, column: int)
    ensures HasCoord(cells + [cell], row, column) ==
      ((row == cell.row && column == cell.column) || HasCoord(cells, row, column))
    decreases cells
  {
    if cells != [] {
      HasCoordAppend(cells[1..], cell, row, column);
      assert cells + [cell] == [cells[0]] + (cells[1..] + [cell]);
    }
  }

  lemma AppendUnique(cells: seq<Cell>, cell: Cell)
    requires UniqueCells(cells) && !HasCoord(cells, cell.row, cell.column)
    ensures UniqueCells(cells + [cell])
    decreases cells
  {
    if cells != [] {
      AppendUnique(cells[1..], cell);
      HasCoordAppend(cells[1..], cell, cells[0].row, cells[0].column);
      assert cells + [cell] == [cells[0]] + (cells[1..] + [cell]);
      assert UniqueCells([cells[0]] + (cells[1..] + [cell]));
    }
  }

  lemma PutStateValid(s: State, row: int, column: int, value: int)
    requires Valid(s)
    requires !s.fixed || (row in s.rows && column in s.columns)
    ensures Valid(State(s.rows, s.columns, DeleteCoord(s.cells, row, column) + [Cell(row, column, value)], s.fixed))
  {
    var remaining := DeleteCoord(s.cells, row, column);
    DeleteValid(s, row, column);
    AppendUnique(remaining, Cell(row, column, value));
    if s.fixed {
      forall i | 0 <= i < |remaining + [Cell(row, column, value)]|
        ensures (remaining + [Cell(row, column, value)])[i].row in s.rows &&
          (remaining + [Cell(row, column, value)])[i].column in s.columns
      {
        if i < |remaining| {
          assert Valid(State(s.rows, s.columns, remaining, s.fixed));
          assert remaining[i].row in s.rows && remaining[i].column in s.columns;
        }
      }
    }
  }

  function Put(s: State, row: int, column: int, value: int): Change
    requires Valid(s)
    ensures Put(s, row, column, value).ok ==> Valid(Put(s, row, column, value).state)
    ensures !Put(s, row, column, value).ok ==> Put(s, row, column, value).state == s
    ensures s.fixed && (row !in s.rows || column !in s.columns) ==>
      !Put(s, row, column, value).ok && Put(s, row, column, value).state == s
  {
    if s.fixed && (row !in s.rows || column !in s.columns) then Change(s, false) else
      var remaining := DeleteCoord(s.cells, row, column);
      PutStateValid(s, row, column, value);
      Change(State(s.rows, s.columns, remaining + [Cell(row, column, value)], s.fixed), true)
  }

  function Delete(s: State, row: int, column: int): Change
    requires Valid(s)
    ensures Delete(s, row, column).ok ==> Valid(Delete(s, row, column).state)
    ensures !Delete(s, row, column).ok ==> Delete(s, row, column).state == s
  {
    if s.fixed && (row !in s.rows || column !in s.columns) then Change(s, false) else
      DeleteValid(s, row, column);
      Change(State(s.rows, s.columns, DeleteCoord(s.cells, row, column), s.fixed), true)
  }

  function TransposeCells(cells: seq<Cell>): seq<Cell>
    ensures |TransposeCells(cells)| == |cells|
    ensures forall r, c :: HasCoord(TransposeCells(cells), r, c) <==> HasCoord(cells, c, r)
    decreases cells
  {
    if cells == [] then [] else
      [Cell(cells[0].column, cells[0].row, cells[0].value)] + TransposeCells(cells[1..])
  }

  lemma TransposeUnique(cells: seq<Cell>)
    requires UniqueCells(cells)
    ensures UniqueCells(TransposeCells(cells))
    decreases cells
  {
    if cells != [] {
      TransposeUnique(cells[1..]);
      assert !HasCoord(TransposeCells(cells[1..]), cells[0].column, cells[0].row);
      assert UniqueCells([Cell(cells[0].column, cells[0].row, cells[0].value)] + TransposeCells(cells[1..]));
    }
  }

  lemma TransposeAt(cells: seq<Cell>, i: nat)
    requires i < |cells|
    ensures TransposeCells(cells)[i] == Cell(cells[i].column, cells[i].row, cells[i].value)
    decreases i
  {
    if i > 0 {
      TransposeAt(cells[1..], i - 1);
    }
  }

  lemma TransposeStateValid(s: State)
    requires Valid(s)
    ensures Valid(State(s.columns, s.rows, TransposeCells(s.cells), s.fixed))
  {
    TransposeUnique(s.cells);
    if s.fixed {
      forall i | 0 <= i < |TransposeCells(s.cells)|
        ensures TransposeCells(s.cells)[i].row in s.columns &&
          TransposeCells(s.cells)[i].column in s.rows
      {
        TransposeAt(s.cells, i);
        assert TransposeCells(s.cells)[i].row == s.cells[i].column;
        assert TransposeCells(s.cells)[i].column == s.cells[i].row;
      }
    }
  }

  function Transpose(s: State): State
    requires Valid(s)
    ensures Valid(Transpose(s))
  {
    TransposeStateValid(s);
    State(s.columns, s.rows, TransposeCells(s.cells), s.fixed)
  }

  function Clear(s: State): State
    ensures Valid(Clear(s))
  {
    State(s.rows, s.columns, [], s.fixed)
  }

  function Get(cells: seq<Cell>, row: int, column: int): (int, bool)
    decreases cells
  {
    if cells == [] then (0, false)
    else if cells[0].row == row && cells[0].column == column then (cells[0].value, true)
    else Get(cells[1..], row, column)
  }
}
