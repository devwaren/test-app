import { Suspense } from "react";
import Spinner from "../Spinner/Spinner";

type Props = {
  children: React.ReactNode;
};
export default function Load({ children }: Props) {
  return <Suspense fallback={<Spinner />}>{children}</Suspense>;
}
