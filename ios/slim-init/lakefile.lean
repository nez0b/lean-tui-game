import Lake
open Lake DSL

package «slimInit» where
  version := v!"0.1.0"

lean_lib «SlimInit» where
  roots := #[`SlimInit]
