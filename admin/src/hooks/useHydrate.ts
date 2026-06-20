import { useState, useEffect } from "react";

type Props<T> = {
  initialize: () => T;
  initialState: T;
};

const useHydrate = <T,>({ initialize, initialState }: Props<T>) => {
  const [state, setState] = useState<T>(initialState);

  useEffect(() => {
    const initializedState = initialize();
    setState(initializedState);
  }, [initialize]);

  return state;
};

export { useHydrate };
