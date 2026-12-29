import math 

import re 



class App:
    def __init__ (self,*args , **kwargs) :
        self . a  =  args[0]
        self.dc = kwargs
        self.ac = args

        print(args)

    def sock_(self,a) :
        print(self.a)
        print(a)


        if self.a  is  a :
            print()
            print("alert")
            print(self.dc)
            print(self.ac)




if  __name__  ==  '__main__' :
    app =App("a",{"compute" : math.pi})
    app.sock_("a")
    
    print(math.pi)

