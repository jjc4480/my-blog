import assert from 'node:assert/strict';
import vm from 'node:vm';
import { readFileSync } from 'node:fs';
const read = name => readFileSync(new URL(`../../content/posts/${name}.md`, import.meta.url), 'utf8');
const blocks = text => [...text.matchAll(/```(?:javascript|ts)\n([\s\S]*?)```/g)].map(x => x[1]);
const prototype = blocks(read('2026-04-30-js-prototype'));
const merge = prototype.find(x => x.includes('function merge('));
const output=[];
vm.runInNewContext(merge,{console:{log:x=>output.push(x)}});
assert.deepEqual(output,[true,undefined]);
const constructor = prototype.find(x => x.includes('function simulateNew(')).split('const alice')[0];
const context=vm.createContext({});
vm.runInContext(constructor,context);
assert.equal(vm.runInContext('simulateNew(function(){return Object.assign(Object.create(null),{ok:true})}).ok',context),true);
assert.equal(vm.runInContext('typeof simulateNew(function(){return function(){}})',context),'function');
assert.throws(()=>structuredClone({f(){}}),{name:'DataCloneError'});
class Sample { constructor(){this.value=1} method(){return 2} }
const clone=structuredClone(new Sample());
assert.deepEqual(clone,{value:1});assert.equal(clone.method,undefined);
const source={date:new Date('2026-01-01T00:00:00Z')};source.self=source;
const copy=structuredClone(source);copy.date.setUTCFullYear(2000);
assert.equal(source.date.getUTCFullYear(),2026);assert.equal(copy.self,copy);
const discount=blocks(read('why-tests-matter'))[0].replace('export function','function').replaceAll(': number','');
vm.runInContext(discount,context);
for(const [price,rate,result] of [[10000,10,9000],[0,100,0],[100,100,0],[100,0,100]]){
 assert.equal(vm.runInContext(`calculateDiscountedPrice(${price},${rate})`,context),result);
}
for(const args of ['NaN,10','Infinity,10','1,NaN','1,Infinity','-1,0','1,101']){
 assert.throws(()=>vm.runInContext(`calculateDiscountedPrice(${args})`,context));
}
console.log('PASS: article prototype outputs, constructor returns, structuredClone, discount boundaries');
