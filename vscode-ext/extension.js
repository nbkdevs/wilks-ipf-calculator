const vscode = require("vscode");

function poly(x, a, b, c, d, e, f) {
  return a + b*x + c*x*x + d*x**3 + e*x**4 + f*x**5;
}
function wilksCoeff(bw, sex) {
  return sex === "male"
    ? 500 / poly(bw, -216.0475144, 16.2606339, -0.002388645, -0.00113732, 7.01863e-06, -1.291e-08)
    : 500 / poly(bw, 594.31747775582, -27.23842536447, 0.82112226871, -0.00930733913, 4.731582e-05, -9.054e-08);
}
function wilks2Coeff(bw, sex) {
  return sex === "male"
    ? 600 / poly(bw, 47.46178854, 8.472061379, 0.07369410346, -0.001395833811, 7.07665973070743e-06, -1.20804336482315e-08)
    : 600 / poly(bw, -125.4255398, 13.71219419, -0.03307250631, -0.001050400051, 9.38773881462799e-06, -2.3334613884954e-08);
}
function ipfGlCoeff(bw, sex) {
  const [a, b, c] = sex === "male" ? [1199.72839, 1025.18162, 0.00921] : [610.32796, 1045.59282, 0.03048];
  return 100 / (a - b * Math.exp(-c * bw));
}

function activate(context) {
  const cmd = vscode.commands.registerCommand("wilksIpf.calculate", async () => {
    const sex = await vscode.window.showQuickPick(["male", "female"], { placeHolder: "Select lifter sex" });
    if (!sex) return;
    const bwStr = await vscode.window.showInputBox({ prompt: "Bodyweight in kg", value: "83" });
    const totStr = await vscode.window.showInputBox({ prompt: "Powerlifting total in kg", value: "600" });
    const bw = parseFloat(bwStr || "");
    const tot = parseFloat(totStr || "");
    if (!bw || !tot || bw <= 0 || tot <= 0) {
      vscode.window.showErrorMessage("Enter positive numbers for bodyweight and total.");
      return;
    }
    const w = (tot * wilksCoeff(bw, sex)).toFixed(2);
    const w2 = (tot * wilks2Coeff(bw, sex)).toFixed(2);
    const ipf = (tot * ipfGlCoeff(bw, sex)).toFixed(2);
    vscode.window.showInformationMessage(`Wilks: ${w} | Wilks2: ${w2} | IPF GL: ${ipf}`);
  });
  context.subscriptions.push(cmd);
}
function deactivate() {}
module.exports = { activate, deactivate };
