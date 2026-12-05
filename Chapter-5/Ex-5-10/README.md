# Exercise 5.10
Rewrite topoSort to use maps instead of slices and eliminate the initial sort.
Verify that the results, though nondeterministic, are valid topological orderings.

topoSort performs topological sort. The textbook version uses a slice to store the the prerequisites of each entry.