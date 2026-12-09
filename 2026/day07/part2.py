import z3
from pathlib import Path

s = z3.Solver()
v = {}
def var( n ):
    return ( v.setdefault( n + "_x", z3.Real( n + "_x" ) ),
             v.setdefault( n + "_y", z3.Real( n + "_y" ) ) )


with open(Path(__file__).with_name('input.txt'), 'r') as input:

    for l in input:
        l.strip()
        match l.split():
            case [ n, "is", "at", p ]:
                x, y = tuple( map( int, p.split( ',' ) ) )
                nx, ny = var( n )
                s.add( nx == x, ny == y )
            case [ n, "is", d, "from", o ]:
                x, y = tuple( map( int, d.split( ',' ) ) )
                nx, ny, ox, oy = *var( n ), *var( o )
                s.add( nx == ox + x, ny == oy + y )
            case [ n, "is", "between", a, "and", b ]:
                nx, ny, ax, ay, bx, by = *var( n ), *var( a ), *var( b )
                s.add( nx == ( ax + bx ) / 2, ny == ( ay + by ) / 2 )
    s.check()
    m = s.model()
    print("%s,%s" % (m[v["SHOVEL_x"]],m[v["SHOVEL_y"]]))
    print("%s,%s" % (m[v["X_x"]], m[v["X_y"]]))