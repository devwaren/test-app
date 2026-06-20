// Mapper.tsx

import { ReactNode } from "@tanstack/react-router";

type MapperProps = {
  array: any[];
  children: (item: any, index: number) => ReactNode;
};

function Mapper({ array, children }: MapperProps) {
  return <>{array.map((item, index) => children(item, index))}</>;
}

export default Mapper;
