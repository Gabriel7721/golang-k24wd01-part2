function counter() {
  let count = 0;

  function closer() {
    count++;
    console.log(count);
  }

  return closer;
}

const increment = counter(); // increment can read & store count

increment()
increment()
increment()
increment()
increment()
console.log("-------------------");
counter()();
counter()();
counter()();
counter()();
counter()();
