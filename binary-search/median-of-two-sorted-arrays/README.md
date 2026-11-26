# Problem
https://leetcode.com/problems/median-of-two-sorted-arrays/description/

Given two sorted arrays nums1 and nums2 of size m and n respectively, return the median of the two sorted arrays.

The overall run time complexity should be $O(\log (m+n))$.



### Example 1:

    Input: nums1 = [1,3], nums2 = [2]
    Output: 2.00000
    Explanation: merged array = [1,2,3] and median is 2.

### Example 2:
    
    Input: nums1 = [1,2], nums2 = [3,4]
    Output: 2.50000
    Explanation: merged array = [1,2,3,4] and median is (2 + 3) / 2 = 2.5.



### Constraints:

    nums1.length == m
    nums2.length == n
    0 <= m <= 1000
    0 <= n <= 1000
    1 <= m + n <= 2000
    -106 <= nums1[i], nums2[i] <= 106
# Solution
### Rationale

A brute force approach would merge the two arrays and the find the median using regular array indexing, but this leads to linear time complexity $O(m+n)$ and the problem is asking for logarithmic time $O(\log (m+n))$. This constraint gives us a hint into how to solve the problem: binary search.

We have to find a middle element(or cut) that perfectly splits both arrays in two, so that every element before the cut is smaller and every element after is larger. Imagine combining both arrays into one sorted array. The median naturally splits this combined array into a **Left Half** and a **Right Half**.

- **Total Even:** Left and Right halves are exactly equal in size.
- **Total Odd:** Left half gets one extra element (the median itself).

The goal of this code is to find a cut in `nums1` and a cut in `nums2` so that:

1. **Size Rule:** The number of elements on the left side of *both* cuts equals our target Left Half size. Remember, the *median* is the middle number in a sorted dataset, separating the higher half from the lower half. Exactly 50% of the data points are smaller than or equal to the median, and 50% are larger than or equal to it. By maintaining this rule, we can find a mid point that is exactly in the middle of both arrays.
2. **Value Rule:** `l1 <= r2` and `l2 <= r1.` Every number on the left side is ≤ every number on the right side.

   Visually, it looks like this:

    ```python
    nums1:  ... l1  |  r1 ...
    nums2:  ... l2  |  r2 ...
    ```

   where:

    - `l1` and `l2` are the elements just before the middle of `nums1` and `nums2`, respectively
    - `r1` and `r2` are the elements right after the middle of `nums1` and `nums2`, respectively

   We’ll call these variables our **delimiting values** as they are what “delimit” the cut.

   Since the arrays are sorted, we already now that `l1 < r1` and `l2 < r2`, so we need to find a **cut**, for which  `l1 <= r2` and `l2 <= r1`. In other words, the left elements of both arrays are smaller than the right elements of both arrays.

   Note that **the cut is not a value or index**, is an imaginary line placed in both arrays. Its purpose is to indicate the positions of the `l1`, `l2`, `r1` and `r2` which are the actual indices. In fact, the return value of the function is an average or one of the values these indices point to.


### Variables

- `n`: combined length of both arrays
- `left`: size of the left side of the hypothetical combined array

### Algorithm

1. We ensure to always do binary search on the smaller array to prevent out-of-bound errors. So we do:

    ```cpp
    if(n1> n2)return findMedianSortedArrays(nums2, nums1);
    ```

2. Setting the target size `left`

    ```go
    //n1, n2 := len(nums1), len(nums2)
    left := (n1 + n2 + 1) / 2
    ```

    - This calculates exactly how many elements need to be in the Left Half. Our code should be able to gracefully handle both even and odd total lengths. We do this is by making it so that **if `n` is odd,** *the left size one item larger than the right size*. This is why we add `+1` to the calculation, so that `left` is always the correct size. For example,

        ```go
        //If n = 5...
        left = (5+1)/2 = 3 //left size has 3 items, right has 2, which is intended
        
        //If n = 6
        left = (6+1)/2 = 3//left and right have both 3 items, which is intended
        ```

    - Further ahead in the code we take this into consideration when calculating the median. Adding `+ 1` gracefully handles both even and odd total lengths, so that the left size always has the right amount of elements.
3. Set limits of binary search `low` and `high`.
    1. We’ll do binary search on `nums1`, so the limit pointers are set on that array
    2. Note that `high` is initialized to `n1` and not `n1 - 1`. Why is that? Because you are binary searching for a **partition line** (the total number of elements to include in the left half), not for a specific array index.

       In an array of length `n1`, there are exactly `n1 + 1` possible places to draw a dividing line.

       If we have `nums1 = [10, 20, 30]` (where `n1 = 3`), here are the possible cuts `mid1` can represent:

        - **`mid1 = 0`:** `| 10, 20, 30` (0 elements taken for the Left Partition)
        - **`mid1 = 1`:** `10 | 20, 30` (1 element taken for the Left Partition)
        - **`mid1 = 2`:** `10, 20 | 30` (2 elements taken for the Left Partition)
        - **`mid1 = 3`:** `10, 20, 30 |` (All 3 elements taken for the Left Partition)

       If you initialized `high := n1 - 1` (which would be 2), the algorithm could never test the scenario where `mid1 = 3`. This would make it impossible to put all elements of `nums1` into the Left Partition, which is a required step if all elements of `nums1` happen to be smaller than the elements in `nums2`.

4. Inside the binary search loop
    1. Set `mid1` and `mid2`, which are the middle cuts of both arrays. We’ll use these indices to set the delimiting values on the current iteration.

        <aside>

           `mid1` and `mid2` are not pointers nor indices. This is why they can reach `len(nums1)` and `len(nums2)`  respectively. They count elements on each side and their purpose is to allows to know where the delimiting are located, which is around them.

        </aside>

       `mid2 = left - mid1` because we have to maintain the **size rule**: “*The number of elements on the left side of both cuts equals our target Left Half size*”. Since we’re doing binary search on `nums1`, this has priority so we first set it’s middle index. We set `nums2` middle index with “what remains” after setting `mid1`. If our target Left Half needs 5 elements in total, and we made a cut at `mid1 = 2` (taking 2 elements from `nums1`), we are mathematically forced to make a cut at `mid2 = 3` in the second array (taking 3 elements from `nums2`).

    2. Determine the boundary values of `l1`,`l2`,`r1` and `r2`.
        1. These values are always right before or after the cuts. They always are because we need them to figure out the value rule explained above.
        2. They’re initially set to `math.MinInt32` and `math.MaxInt32` so that when a cut is at the edge of the array, those values can be safely ignored without interfering with our calculations.

           Remember the core rule for a valid cut: every number on the left must be less than or equal to every number on the right (`l1 <= r2` and `l2 <= r1`). For example, if `nums1 = [2]`, then `mid1 = 0`. In that case there is no numbers to the left of `mid1`, so we can’t properly evaluate the `l1 <= r2` condition. By setting `l1` to an “infinitely smaller” value than anything else, the condition will always be `true`, and that allow us to say “there is no conflict here and this might be a valid cut, so move on”, without having to write messy if/else logic.

    3. When `l1 <= r2 && l2 <= r1` we found a perfect cut! So:
        1. If total length is odd, the median is just the biggest number on the left.
        2. If total length is even, it's the average of the biggest number on the left and the smallest number on the right.

           **Why is it that the first "middle" element is the largest value in the left partition(`max(l1,l2)`), and the second "middle" element is the smallest value in the right partition(`min(r1,r2)`)**? Think about how you’d find the median in an already merged array like `[10, 20, 30, 40, 50, 60]`. If you slice it in half,

           Left partition: [10, 20, 30]

           Right partition: [40, 50, 60]

           To find the median you need to pick 30 and 40, and divide them between 2. These values are the max in the left partition and the min in the right partition, respectively.

           When your binary search successfully finds the correct partition (when `l1 <= r2` and `l2 <= r1`), it means you have virtually built that perfectly divided Left Partition and Right Partition.

           **Finding the first "middle" element (Left side of the line):**
           Your virtual Left Partition is made of two chunks: the left part of `nums1` and the left part of `nums2`.

            - `l1` is the largest number in the `nums1` chunk.
            - `l2` is the largest number in the `nums2` chunk.
              Since you need the single largest number in the *entire* Left Partition to act as your first middle element, you just take the biggest of those two: `max(l1, l2)`.

           **Finding the second "middle" element (Right side of the line):**
           Your virtual Right Partition is made of the remaining chunks of `nums1` and `nums2`.

            - `r1` is the smallest number in the `nums1` chunk.
            - `r2` is the smallest number in the `nums2` chunk.
              Since you need the single smallest number in the *entire* Right Partition to act as your second middle element, you take the smallest of those two: `min(r1, r2)`.
    4. Adjusting the cut
        1. If `l1 > r2`, it means we included too many large numbers from `nums1` in the Left Half. We need to shrink `nums1`'s left side, so we move our search space to the left (`high = mid1 - 1`). Otherwise, we move it to the right.