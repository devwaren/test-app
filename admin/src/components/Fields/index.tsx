import { lazy } from "react";
const Field = lazy(() => import("./Field.tsx"));
const FieldArray = lazy(() => import("./FieldArray.tsx"));
const Mapper = lazy(() => import("./Mapper.tsx"));

export { Field, FieldArray, Mapper };
