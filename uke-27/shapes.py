"""Generate GTR tails by tracking labels through each gravity step."""
from itertools import combinations, product

def groups(board):
    unseen = set(board)
    while unseen:
        start = unseen.pop()
        group = [start]
        for x,y in group:
            for p in ((x+1,y),(x-1,y),(x,y+1),(x,y-1)):
                if p in unseen and board[p] == board[start]:
                    group.append(p)
                    unseen.remove(p)
        if len(group) >= 4:
            yield set(group)

def check(cols):
    board = {(x,y):c for x,col in enumerate(cols) for y,c in enumerate(col)}
    if list(groups(board)):
        return
    board[0,3] = 'A'
    edges = set()
    for label in 'ABCD':
        for (x,y),c in board.items():
            for p in ((x+1,y),(x,y+1)):
                if p in board and c != board[p]:
                    edges.add(''.join(sorted([c,board[p]])))
        if list(groups(board)) != [{p for p,c in board.items() if c == label}]:
            return
        board = {(x,sum(i==x and j<y and v!=label for (i,j),v in board.items())):c
                 for (x,y),c in board.items() if c != label}
    return ''.join(sorted(edges))

def generate():
    for h in product(range(1,5),repeat=4):
        if sum(h)!=9 or h[0]<2:
            continue
        free = [(x,y) for x,n in enumerate(h,2) for y in range(n) if (x,y)!=(2,1)]
        for cs in combinations(free[1:],3):
            cols = ['BAA','BAB'] + [
                ''.join('B' if (x,y)==(2,1) else 'C' if (x,y) in cs+(free[0],) else 'D'
                        for y in range(n)) for x,n in enumerate(h,2)]
            if check(cols):
                yield cols

if __name__ == '__main__':
    for cols in generate():
        for x in range(2,6):
            target = cols.copy()
            target[x] += 'E'
            edges = check(target)
            if edges:
                print(*target, edges)
