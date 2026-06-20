
export type NodeStream = (url: string, ssrManifest: any, options: any) => { pipe: (stream: NodeJS.WritableStream) => void; abort: () => void }

export type NodeReadableStream = (url: string, ssrManifest: any, options: any) => { pipe: (stream: NodeJS.WritableStream) => void; abort: () => void };

export type ViteServer = ViteDevServer | undefined