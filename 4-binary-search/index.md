### Binary Search :

- find the mid value and eliminate one side on basis of some logic.
- condition :
    - **Rotated sorted array :** Check which side is sorted and then find where element could lie and take that side.
- in case we are slicing the array, eliminating one and taking the other, consider

```
// 1
while(start < end){


	return start;  // or return end; both are same
}

// 2
while(start <= end){

	return mid or start or end;
}

```

```ts
function binarySearch(arr: number[], n: number): number {
	let left = 0;
	let right = arr.length - 1;

	while (left <= right) {
		const mid = Math.floor(left + (right - left) / 2); // Cleaner mid calculation

		if (arr[mid] === n)
			return mid; // Found
		else if (arr[mid] < n)
			left = mid + 1; // Search right half
		else right = mid - 1; // Search left half
	}

	return -1; // Not found
}

// Example Usage
const arr: number[] = [1, 3, 5, 7, 9, 11, 13];
console.log(binarySearch(arr, 7)); // Output: 3
console.log(binarySearch(arr, 2)); // Output: -1 (Not found)
```

### 🛠 **Complexity Analysis**

- **Time Complexity:** O(log⁡n) → Since we halve the search space each time.
- **Space Complexity:** O(1) → Uses constant extra space.

### ❤️‍🔥 Binary Search using Recursion

```ts
function binary(left: number, right: number, arr: number[], n: number): number {
	if (left > right) {
		return -1;
	}
	const mid = Math.floor(left + (right - left) / 2);
	if (arr[mid] === n) {
		return mid;
	} else if (arr[mid] > n) {
		return binary(left, mid - 1, arr, n);
	} else return binary(mid + 1, right, arr, n);
}
```

### 🛠 **Complexity Analysis**

- **Time Complexity:** O(log⁡n) → Since we halve the search space each time.
- **Space Complexity:** O(n) → Uses constant extra space.

### 🌟Problem solution pattern :

- The solution of the problem can be **left , right , mid** depending on the problem statement.
- Even the solution can be different iteration of them.
    - As we have seen in case of **5finding floor and ceil** value of an array, the solution was second last iteration of left and right.
- Sometimes we maintain a **result value**.
    - eg. 2 upper and lower bound problem.
- Some question requires slicing the array, consider
    - terminate the loop at start == end.
    - return either start or end.

```ts
while (start < end) {
	// start = mid + 1
	// end =  mid ;

	return start; // or return end; both are same
}
```

- eliminate on basis of index number.
    - Ques : find single element (12) :
    - eleminate on basis of whether index number is even or odd.
    - if even then next element should be equal.
