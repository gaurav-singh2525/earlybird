// Declaration merging: @cloudflare/workers-types declares an empty
// `Cloudflare.GlobalProps`; re-declaring it here tells TypeScript what our main
// module exports, so `exports.default.fetch()` in tests is type-checked.
declare namespace Cloudflare {
  interface GlobalProps {
    mainModule: typeof import("./index");
  }
}
