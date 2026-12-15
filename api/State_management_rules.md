# State Management Guidelines

1. Before adding state, check whether the required data already exists in Inertia page props, shared props, React state or an existing store.

2. If multiple components need the same data, avoid making each component independently fetch it.

3. Prefer sharing data through existing architecture rather than creating duplicate state.

4. Use component-local state for data needed only by one component.

5. Use lifted state or Context when multiple related components need the same data.

6. Use an existing shared store when data must be accessed across distant components.

7. Distinguish server state from client/UI state.

8. Do not confuse storing a value in a JavaScript variable with managing reactive React state.

9. Do not introduce a new state-management library without investigating the current implementation.

10. Avoid unnecessary useEffect hooks and duplicate data-fetching logic.

11. Define when cached data should be reused, refreshed or invalidated.

12. Ensure mutations update or invalidate the relevant shared data.

13. Preserve authentication, authorization and tenant isolation.

14. Do not eliminate legitimate Inertia navigation requests merely to reduce Network tab activity.

15. Measure actual API request behaviour before and after implementation.