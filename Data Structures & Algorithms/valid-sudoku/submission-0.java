class Solution {

    public boolean isValidSudoku(char[][] board) {
        return isRowValid(board) &&
               isColValid(board) &&
               isBoxValid(board);
    }

    boolean isRowValid(char[][] board) {
        for (int i = 0; i < 9; i++) {
            boolean[] seen = new boolean[9];
            for (int j = 0; j < 9; j++) {
                if (board[i][j] == '.') continue;

                int num = board[i][j] - '1';
                if (seen[num]) return false;
                seen[num] = true;
            }
        }
        return true;
    }

    boolean isColValid(char[][] board) {
        for (int j = 0; j < 9; j++) {
            boolean[] seen = new boolean[9];
            for (int i = 0; i < 9; i++) {
                if (board[i][j] == '.') continue;

                int num = board[i][j] - '1';
                if (seen[num]) return false;
                seen[num] = true;
            }
        }
        return true;
    }

    boolean isBoxValid(char[][] board) {
        for (int row = 0; row < 9; row += 3) {
            for (int col = 0; col < 9; col += 3) {

                boolean[] seen = new boolean[9];

                for (int i = 0; i < 3; i++) {
                    for (int j = 0; j < 3; j++) {
                        char c = board[row + i][col + j];
                        if (c == '.') continue;

                        int num = c - '1';
                        if (seen[num]) return false;
                        seen[num] = true;
                    }
                }
            }
        }
        return true;
    }
}
