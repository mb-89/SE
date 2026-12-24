// after seed.js: each card is a real small part of the rig, and the yes and the sending back fit its new text
'use strict';
const fs = require('fs'), crypto = require('crypto'), sha = (t) => crypto.createHash('sha256').update(t).digest('hex');
const parts = {
  10: ['Average', 'a run of the rig gives one steady value in place of a jumping one', 'Mean gives the mean of the last n values of a sensor, and an error for none', 'func Mean(values []float64, n int) (float64, error)'],
  11: ['Pump', 'the pump runs at the speed that the person asked for', 'Duty turns a speed in percent into the duty of the motor driver, 0 to 255', 'func Duty(percent float64) (uint8, error)'],
  12: ['Flow', 'the rig knows how much water runs', 'Litres turns the pulses of the flow sensor into litres', 'func Litres(pulses int) (float64, error)'],
  13: ['Pressure', 'the rig knows the pressure in the tank', 'Bar turns the current of the pressure sensor, 4 to 20 mA, into 0 to 10 bar', 'func Bar(milliamps float64) (float64, error)'],
  14: ['Temperature', 'the rig knows the temperature of the tank', 'Celsius turns the resistance of a PT100 into degrees: 100 ohms are 0 degrees, each 0.385 ohms more are one degree more', 'func Celsius(ohms float64) (float64, error)'],
  15: ['Valve', 'the valve opens only while the pump runs', 'Open says whether the valve may open', 'func Open(pumpRuns bool) bool'],
  16: ['Alarm', 'the person hears it when the tank is too hot', 'Alarm says whether a temperature is over the limit, and stays on until it is 2 degrees below', 'func (a *Alarm) Over(celsius float64) bool'],
};
const file = process.env.FLOW_GITHUB, hub = JSON.parse(fs.readFileSync(file, 'utf8')), repo = hub.repos['mb-89/rig'];
repo.heads = { main: 'c1' }; repo.commits = {}; repo.pushed = {}; hub.archived = []; hub.started = 0;
for (const i of repo.issues) {
  const [name, outcome, does, fn] = parts[i.number], n = i.number, was = sha(i.body);
  const missing = n === 13 ? 'What the function gives for a silent sensor is not said.' : 'Every value outside the range is an error.';
  i.title = `WP-${n} ${name}`;
  i.body = i.body.replace(/Error IDs for notes and the log/g, name).replace(/^kind: port$/m, 'kind: feature').replace(/^element: Learn$/m, 'element: Rig').replace(/serves: \[Q5\]/, 'serves: [R1]').replace(/\(Q5\)/, '(R1)')
    .replace(/^Outcome: a person who sees.*$/m, `Outcome: ${outcome}.`).replace('"Give each notes and log error its ID."', `"${does.split(',')[0]}."`).replace('the ER1.0 check finds no error without an ID', 'the tests of the part cover its normal values, its limits and its errors')
    .replace(/^Bottom line: every error of notes.*$/m, `Bottom line: ${outcome}.`).replace(/^One table of IDs per package.*$/m, `One Go package in parts/${n}/. ${does}: \`${fn}\`.`)
    .replace('learn/notes, log/write', `\`${fn}\``).replace('Wrapped errors lose the ID: errors.As in every test', missing).replace('One table and its reader.', 'One function with its tests.')
    .replace(/Each module names its own error IDs.*collects them\./, 'The part knows no other part.').replace(/^Bottom line: 14 errors get IDs.*$/m, `Bottom line: one function, ${does.split(',')[0]}.`)
    .replace(/^Bottom line: done: 14 errors.*$/m, 'Bottom line: done: the function and its tests.').replace(/Met: `se note list`.*?store\./, `go test ./parts/${n}/ is green.`).replace('The split of one error (medium).', 'None.');
  for (const c of repo.comments[n]) c.body = c.body.split(was).join(sha(i.body));
}
fs.writeFileSync(file, JSON.stringify(hub));
