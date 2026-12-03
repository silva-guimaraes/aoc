import functools
import collections
import operator
input = list(map(int, open('01.txt').read().strip().split()))
c = collections.Counter(input)
r = lambda r: functools.reduce(operator.mul, sorted(c, reverse=r, key=lambda x: c[x])[:3])
print(r(True))
print(r(False))
