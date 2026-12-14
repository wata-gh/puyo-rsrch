"""Audit saved paths independently and tabulate paired measurements."""
import csv
import sys
from pathlib import Path
from statistics import mean
from shapes import groups

root = Path(sys.argv[1])
methods = 'count one color exclusive region all tie'.split()


def read(name):
    with (root / (name+'.csv')).open() as f:
        return list(csv.DictReader(f))


def replay(row):
    seq, path = row['sequence'], row['path']
    cols = list(['21','21','','','',''] if seq[:4]=='1212' else ['1','1','2','3','',''])
    splits = 0
    assert len(path)==24
    for i in range(6):
        x,z,a,b = path[4*i:4*i+4]
        x,z = int(x),int(z)
        assert z-x in (0,1) and sorted(a+b)==sorted(seq[4+2*i:6+2*i])
        splits += len(cols[x])!=len(cols[z])
        cols[x]+=a
        cols[z]+=b
        board = {(x,y):c for x,col in enumerate(cols) for y,c in enumerate(col)}
        assert not list(groups(board))
    assert splits==int(row['split'])
    board[0,3]=cols[0][1]
    for _ in range(4):
        clear, = groups(board)
        assert len(clear)==4
        board = {(x,sum(i==x and j<y and (i,j) not in clear for i,j in board)):c
                 for (x,y),c in board.items() if (x,y) not in clear}
    assert len(board)==1


def table(rows, short=False):
    base = {r['id']:r for r in rows if r['method']=='count'}
    if short:
        print('|方式|最善保持数|平均損失 (pp)|評価 μs|')
        print('|---|---:|---:|---:|')
    else:
        print('|方式|完成数|勝/負|ちぎり|保持|ノード|μs/手|KiB/列|')
        print('|---|---:|---:|---:|---:|---:|---:|---:|')
    for method in methods:
        rs = [r for r in rows if r['method']==method]
        assert len(rs)==len(base)
        def avg(key):
            return mean(int(r[key]) for r in rs)
        if short:
            print(f"|{method}|{sum(int(r['kept']) for r in rs)}|{(avg('best')-avg('selected'))*100/256:.3f}|{avg('ns')/1000:.1f}|")
            continue
        wins = losses = 0
        done = []
        for r in rs:
            b = base[r['id']]
            assert b['sequence']==r['sequence']
            wins += r['success']>b['success']
            losses += r['success']<b['success']
            if r['success']=='1':
                replay(r)
                done.append(int(r['split']))
        split = f'{mean(done):.2f}' if done else '—'
        print(f"|{method}|{len(done)}|{wins}/{losses}|{split}|{avg('kept'):.1f}|{avg('nodes'):.0f}|{avg('ns')/6000:.1f}|{avg('bytes')/1024:.0f}|")


oracle = {r['sequence']:r['success'] for r in read('oracle')}
print('全探索で完成可能な列数',sum(int(r['success']) for r in read('oracle')))
for r in read('oracle'):
    if r['success']=='1':
        replay(r)
table(read('short'),True)
for name in ['train','width','time','possible','possible_time']:
    rows = read(name)
    if name in ('width','time'):
        assert all(r['success']<=oracle[r['sequence']] for r in rows)
    if name.startswith('possible'):
        assert not set(oracle).intersection(r['sequence'] for r in rows)
    print(f'\n### {name}\n')
    table(rows)
