// Match the line of an unrelated Go closure to exercise deferred callable identity.
// The binding remains JavaScript even when cross-function lexical state is unknown.
const systemText = (value) => String(value);
function sideEffect(value) { console.log(value); }
class First { perform() { console.log("first"); } }
class Second { perform() { console.log("second"); } }
function factory(flag) { return flag ? new First() : new Second(); }
function audit(flag, dynamic) {
  const source = systemText("input"); // call:systemText
  sideEffect(source); // call:sideEffect
  const item = factory(flag); // call:factory
  item.perform(); // call:perform
  dynamic.perform(); // call:perform
}
