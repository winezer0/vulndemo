function systemText(value) { return String(value); }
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
